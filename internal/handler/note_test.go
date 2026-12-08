package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"notes-api/internal/middleware"
	"notes-api/internal/model"
	"notes-api/internal/repository"
	"notes-api/internal/service"
	"notes-api/pkg/response"

	"github.com/gin-gonic/gin"
)

// fakeNoteRepo stands in for the database. Embedding the interface means we
// only write the methods these tests actually call.
type fakeNoteRepo struct {
	repository.NoteRepository

	gotQuery  repository.NoteQuery
	created   *model.Note
	deleteErr error
}

func (f *fakeNoteRepo) Create(_ context.Context, note *model.Note) error {
	f.created = note
	return nil
}

func (f *fakeNoteRepo) GetAllByUser(_ context.Context, _ uint, query repository.NoteQuery) ([]model.Note, error) {
	f.gotQuery = query
	return []model.Note{}, nil
}

// GetByID returns a note owned by user 0, which is the caller in these tests
// because they run without the auth middleware.
func (f *fakeNoteRepo) GetByID(_ context.Context, id uint) (*model.Note, error) {
	return &model.Note{ID: id}, nil
}

func (f *fakeNoteRepo) DeleteForUser(context.Context, uint, uint) error {
	return f.deleteErr
}

func serve(repo repository.NoteRepository, method, path, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middleware.ErrorMiddleware())
	NewNoteHandler(service.NewNoteService(repo)).RegisterRoutes(router.Group(""))

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))

	return rec
}

func TestCreateNoteValidation(t *testing.T) {
	long := func(n int) string { return strings.Repeat("a", n) }

	tests := []struct {
		name      string
		body      string
		want      int
		wantCode  string
		wantField string
	}{
		{name: "valid", body: `{"title":"Hi","priority":"high"}`, want: http.StatusCreated},
		{name: "title at limit", body: `{"title":"` + long(200) + `"}`, want: http.StatusCreated},
		{name: "body at limit", body: `{"title":"Hi","body":"` + long(10000) + `"}`, want: http.StatusCreated},
		{name: "missing title", body: `{}`, want: 400, wantCode: "VALIDATION_ERROR", wantField: "title"},
		{name: "short title", body: `{"title":"a"}`, want: 400, wantCode: "VALIDATION_ERROR", wantField: "title"},
		{name: "short after trim", body: `{"title":"  a  "}`, want: 400, wantCode: "VALIDATION_ERROR", wantField: "title"},
		{name: "long title", body: `{"title":"` + long(201) + `"}`, want: 400, wantCode: "VALIDATION_ERROR", wantField: "title"},
		{name: "long body", body: `{"title":"Hi","body":"` + long(10001) + `"}`, want: 400, wantCode: "VALIDATION_ERROR", wantField: "body"},
		{name: "bad priority", body: `{"title":"Hi","priority":"urgent"}`, want: 400, wantCode: "VALIDATION_ERROR", wantField: "priority"},
		{name: "malformed JSON", body: `{bad`, want: 400, wantCode: "INVALID_REQUEST"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(&fakeNoteRepo{}, http.MethodPost, "/notes", tt.body)

			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body)
			}

			if tt.wantCode == "" {
				return
			}

			var got response.ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode: %v", err)
			}

			if got.Success || got.Error != tt.wantCode {
				t.Errorf("got %+v, want error code %q", got, tt.wantCode)
			}

			if tt.wantField != "" && (len(got.Details) != 1 || got.Details[0].Field != tt.wantField) {
				t.Errorf("details = %+v, want field %q", got.Details, tt.wantField)
			}
		})
	}
}

func TestCreateNoteDefaultsPriority(t *testing.T) {
	repo := &fakeNoteRepo{}

	serve(repo, http.MethodPost, "/notes", `{"title":"Hi"}`)

	if repo.created == nil || repo.created.Priority != model.PriorityMedium {
		t.Errorf("created = %+v, want priority %q", repo.created, model.PriorityMedium)
	}
}

func TestListNotesQuery(t *testing.T) {
	tests := []struct {
		name  string
		query string
		code  int
		want  repository.NoteQuery
	}{
		{name: "defaults to newest first", code: 200, want: repository.NoteQuery{SortBy: "created_at", Desc: true}},
		{name: "title is trimmed", query: "?title=%20milk%20", code: 200, want: repository.NoteQuery{Title: "milk", SortBy: "created_at", Desc: true}},
		{name: "sort by title", query: "?sort=title&order=asc", code: 200, want: repository.NoteQuery{SortBy: "title"}},
		{name: "unknown column", query: "?sort=user_id", code: 400},
		{name: "SQL in sort", query: "?sort=title%3BDROP%20TABLE%20notes", code: 400},
		{name: "bad order", query: "?order=sideways", code: 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeNoteRepo{}

			rec := serve(repo, http.MethodGet, "/notes"+tt.query, "")

			if rec.Code != tt.code {
				t.Fatalf("status = %d, want %d", rec.Code, tt.code)
			}

			// A rejected request leaves gotQuery empty: no query was run.
			if repo.gotQuery != tt.want {
				t.Errorf("query = %+v, want %+v", repo.gotQuery, tt.want)
			}
		})
	}
}

func TestDeleteNote(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		deleteErr error
		want      int
	}{
		{name: "deleted", path: "/notes/1", want: http.StatusNoContent},
		{name: "not found", path: "/notes/1", deleteErr: repository.ErrNotFound, want: http.StatusNotFound},
		{name: "invalid id", path: "/notes/abc", want: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(&fakeNoteRepo{deleteErr: tt.deleteErr}, http.MethodDelete, tt.path, "")

			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}

			if tt.want == http.StatusNoContent && rec.Body.Len() != 0 {
				t.Errorf("204 response has a body: %q", rec.Body.String())
			}
		})
	}
}

func TestBodyTooLarge(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middleware.ErrorMiddleware(), middleware.LimitBody(20))
	NewNoteHandler(service.NewNoteService(&fakeNoteRepo{})).RegisterRoutes(router.Group(""))

	rec := httptest.NewRecorder()
	body := strings.NewReader(`{"title":"much longer than twenty bytes"}`)
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/notes", body))

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want 413: %s", rec.Code, rec.Body)
	}
}
