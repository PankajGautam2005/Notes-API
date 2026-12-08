package handler

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"notes-api/internal/middleware"
	"notes-api/internal/model"
	"notes-api/internal/platform/token"
	"notes-api/internal/repository"
	"notes-api/internal/service"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const secret = "test-secret"

// stubNotes holds one note, owned by user 1.
type stubNotes struct {
	repository.NoteRepository
	err error // when set, every call fails
}

func (s stubNotes) find(id uint) (*model.Note, error) {
	if s.err != nil {
		return nil, s.err
	}
	if id != 10 {
		return nil, repository.ErrNotFound
	}
	return &model.Note{ID: 10, UserID: 1, Title: "Mine"}, nil
}

func (s stubNotes) Create(context.Context, *model.Note) error { return s.err }

func (s stubNotes) GetByID(_ context.Context, id uint) (*model.Note, error) { return s.find(id) }

func (s stubNotes) GetByIDForUser(_ context.Context, id, userID uint) (*model.Note, error) {
	if userID != 1 {
		return nil, repository.ErrNotFound
	}
	return s.find(id)
}

func (s stubNotes) GetAllByUser(context.Context, uint, repository.NoteQuery) ([]model.Note, error) {
	return []model.Note{}, s.err
}

func (s stubNotes) UpdateForUser(context.Context, *model.Note, uint) error { return s.err }

func (s stubNotes) DeleteForUser(context.Context, uint, uint) error { return s.err }

// stubUsers knows one account: asha@x.test / password123, with ID 1.
type stubUsers struct {
	user *model.User
	err  error
}

func (s stubUsers) Create(_ context.Context, user *model.User) error {
	user.ID = 2
	return s.err
}

func (s stubUsers) GetByEmail(_ context.Context, email string) (*model.User, error) {
	if s.err != nil {
		return nil, s.err
	}
	if email != s.user.Email {
		return nil, repository.ErrNotFound
	}
	return s.user, nil
}

func (s stubUsers) GetByID(_ context.Context, id uint) (*model.User, error) {
	if s.err != nil {
		return nil, s.err
	}
	if id != s.user.ID {
		return nil, repository.ErrNotFound
	}
	return s.user, nil
}

func (s stubUsers) List(context.Context) ([]model.User, error) {
	return []model.User{*s.user}, s.err
}

// stubTokens accepts only the refresh token "good".
type stubTokens struct{ err error }

func (s stubTokens) Create(context.Context, *model.RefreshToken) error { return s.err }

func (s stubTokens) Consume(_ context.Context, hash string) (*model.RefreshToken, error) {
	if hash == fmt.Sprintf("%x", sha256.Sum256([]byte("good"))) {
		return &model.RefreshToken{UserID: 1}, s.err
	}
	return nil, repository.ErrNotFound
}

func (s stubTokens) Revoke(context.Context, string) error { return s.err }

// newAPI wires every handler as main does. dbErr makes the repositories fail.
func newAPI(t *testing.T, dbErr error) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	users := stubUsers{
		user: &model.User{ID: 1, Email: "asha@x.test", Role: model.RoleUser, PasswordHash: string(hash)},
		err:  dbErr,
	}
	authService := service.NewAuthService(users, stubTokens{err: dbErr}, secret)
	authHandler := NewAuthHandler(authService)

	router := gin.New()
	router.Use(middleware.ErrorMiddleware())
	authHandler.RegisterRoutes(&router.RouterGroup)

	protected := router.Group("")
	protected.Use(middleware.AuthRequired(secret))
	authHandler.RegisterProtectedRoutes(protected)
	NewNoteHandler(service.NewNoteService(stubNotes{err: dbErr})).RegisterRoutes(protected)

	admin := protected.Group("/admin")
	admin.Use(middleware.RequireRole(model.RoleAdmin))
	NewAdminHandler(authService).RegisterRoutes(admin)

	return router
}

func send(t *testing.T, router *gin.Engine, method, path, body string, userID uint, role string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if userID != 0 {
		signed, err := token.Generate(userID, role, secret)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+signed)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	return rec
}

func TestEndpoints(t *testing.T) {
	const (
		anonymous = 0
		owner     = 1
		other     = 2
	)
	user, admin := model.RoleUser, model.RoleAdmin

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		userID uint
		role   string
		want   int
	}{
		{"register", "POST", "/auth/register", `{"name":"B","email":"b@x.test","password":"password123"}`, anonymous, "", 201},
		{"register invalid", "POST", "/auth/register", `{"email":"nope"}`, anonymous, "", 400},
		{"register duplicate", "POST", "/auth/register", `{"name":"A","email":"asha@x.test","password":"password123"}`, anonymous, "", 409},
		{"login", "POST", "/auth/login", `{"email":"asha@x.test","password":"password123"}`, anonymous, "", 200},
		{"login wrong password", "POST", "/auth/login", `{"email":"asha@x.test","password":"wrongpass1"}`, anonymous, "", 401},
		{"login invalid", "POST", "/auth/login", `{}`, anonymous, "", 400},
		{"refresh", "POST", "/auth/refresh", `{"refresh_token":"good"}`, anonymous, "", 200},
		{"refresh unknown", "POST", "/auth/refresh", `{"refresh_token":"bad"}`, anonymous, "", 401},
		{"refresh invalid", "POST", "/auth/refresh", `{}`, anonymous, "", 400},
		{"logout", "POST", "/auth/logout", `{"refresh_token":"good"}`, anonymous, "", 204},
		{"logout invalid", "POST", "/auth/logout", `{}`, anonymous, "", 400},
		{"me", "GET", "/auth/me", "", owner, user, 200},
		{"me anonymous", "GET", "/auth/me", "", anonymous, "", 401},
		{"me deleted account", "GET", "/auth/me", "", other, user, 404},

		{"create", "POST", "/notes", `{"title":"Hi"}`, owner, user, 201},
		{"create invalid", "POST", "/notes", `{"title":"a"}`, owner, user, 400},
		{"create anonymous", "POST", "/notes", `{"title":"Hi"}`, anonymous, "", 401},
		{"list", "GET", "/notes", "", owner, user, 200},
		{"list anonymous", "GET", "/notes", "", anonymous, "", 401},
		{"get", "GET", "/notes/10", "", owner, user, 200},
		{"get someone else's", "GET", "/notes/10", "", other, user, 404},
		{"get missing", "GET", "/notes/99", "", owner, user, 404},
		{"get bad id", "GET", "/notes/abc", "", owner, user, 400},
		{"update", "PUT", "/notes/10", `{"title":"New"}`, owner, user, 200},
		{"update invalid", "PUT", "/notes/10", `{}`, owner, user, 400},
		{"update bad id", "PUT", "/notes/0", `{"title":"New"}`, owner, user, 400},
		{"update someone else's", "PUT", "/notes/10", `{"title":"New"}`, other, user, 403},
		{"update missing", "PUT", "/notes/99", `{"title":"New"}`, owner, user, 404},
		{"delete", "DELETE", "/notes/10", "", owner, user, 204},
		{"delete someone else's", "DELETE", "/notes/10", "", other, user, 403},
		{"admin deletes any", "DELETE", "/notes/10", "", other, admin, 204},
		{"delete missing", "DELETE", "/notes/99", "", owner, user, 404},

		{"dashboard", "GET", "/admin/dashboard", "", owner, admin, 200},
		{"list users", "GET", "/admin/users", "", owner, admin, 200},
		{"list users as user", "GET", "/admin/users", "", owner, user, 403},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(t, newAPI(t, nil), tt.method, tt.path, tt.body, tt.userID, tt.role)

			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body)
			}
		})
	}
}

// Every endpoint must turn a database failure into a 500 that hides details.
func TestEndpointsWhenDatabaseFails(t *testing.T) {
	router := newAPI(t, errors.New("secret database detail"))

	tests := []struct{ method, path, body string }{
		{"POST", "/auth/login", `{"email":"asha@x.test","password":"password123"}`},
		{"POST", "/auth/refresh", `{"refresh_token":"good"}`},
		{"POST", "/auth/logout", `{"refresh_token":"good"}`},
		{"POST", "/notes", `{"title":"Hi"}`},
		{"GET", "/notes", ""},
		{"GET", "/notes/10", ""},
		{"PUT", "/notes/10", `{"title":"New"}`},
		{"DELETE", "/notes/10", ""},
		{"GET", "/admin/users", ""},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := send(t, router, tt.method, tt.path, tt.body, 1, model.RoleAdmin)

			if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "secret") {
				t.Errorf("got %d: %s", rec.Code, rec.Body)
			}
		})
	}
}
