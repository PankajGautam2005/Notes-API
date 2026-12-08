package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"notes-api/internal/model"
	"notes-api/internal/platform/token"
	"notes-api/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

const testSecret = "test-secret"

// fakeUserRepo keeps users in a map instead of a database.
type fakeUserRepo struct {
	users     map[string]*model.User
	getErr    error
	createErr error
}

func (f *fakeUserRepo) GetByID(_ context.Context, id uint) (*model.User, error) {
	for _, user := range f.users {
		if user.ID == id {
			return user, nil
		}
	}

	return nil, repository.ErrNotFound
}

func (f *fakeUserRepo) List(context.Context) ([]model.User, error) {
	return nil, nil
}

// fakeTokenRepo maps a token hash to the token record.
type fakeTokenRepo map[string]*model.RefreshToken

func (f fakeTokenRepo) Create(_ context.Context, t *model.RefreshToken) error {
	f[t.TokenHash] = t
	return nil
}

func (f fakeTokenRepo) Consume(ctx context.Context, hash string) (*model.RefreshToken, error) {
	t, ok := f[hash]
	if !ok || t.RevokedAt != nil || time.Now().After(t.ExpiresAt) {
		return nil, repository.ErrNotFound
	}

	return t, f.Revoke(ctx, hash)
}

func (f fakeTokenRepo) Revoke(_ context.Context, hash string) error {
	if t, ok := f[hash]; ok {
		now := time.Now()
		t.RevokedAt = &now
	}

	return nil
}

func (f *fakeUserRepo) GetByEmail(_ context.Context, email string) (*model.User, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}

	if user, ok := f.users[email]; ok {
		return user, nil
	}

	return nil, repository.ErrNotFound
}

func (f *fakeUserRepo) Create(_ context.Context, user *model.User) error {
	if f.createErr != nil {
		return f.createErr
	}

	user.ID = 7
	f.users[user.Email] = user

	return nil
}

// newTestService uses the cheapest bcrypt cost so the tests stay fast.
func newTestService(repo repository.UserRepository) *AuthService {
	s := NewAuthService(repo, fakeTokenRepo{}, testSecret)
	s.bcryptCost = bcrypt.MinCost

	return s
}

func TestRegisterHashesWithCost12(t *testing.T) {
	repo := &fakeUserRepo{users: map[string]*model.User{}}

	result, err := NewAuthService(repo, fakeTokenRepo{}, testSecret).
		Register(context.Background(), "Asha", "asha@x.test", "password123")
	if err != nil {
		t.Fatal(err)
	}

	cost, err := bcrypt.Cost([]byte(result.User.PasswordHash))
	if err != nil || cost != 12 {
		t.Errorf("bcrypt cost = %d (%v), want 12", cost, err)
	}
}

func TestRegister(t *testing.T) {
	errDB := errors.New("database is down")

	tests := []struct {
		name      string
		userName  string
		email     string
		password  string
		getErr    error
		createErr error
		wantErr   error
	}{
		{name: "success", userName: "Asha", email: " NEW@x.test ", password: "password123"},
		{name: "72 byte password", userName: "Asha", email: "new@x.test", password: strings.Repeat("a", 72)},
		{name: "blank name", userName: "  ", email: "new@x.test", password: "password123", wantErr: ErrInvalidInput},
		{name: "bad email", userName: "Asha", email: "nope", password: "password123", wantErr: ErrInvalidInput},
		{name: "email with display name", userName: "Asha", email: "Asha <new@x.test>", password: "password123", wantErr: ErrInvalidInput},
		{name: "short password", userName: "Asha", email: "new@x.test", password: "1234567", wantErr: ErrInvalidPassword},
		{name: "73 byte password", userName: "Asha", email: "new@x.test", password: strings.Repeat("a", 73), wantErr: ErrInvalidPassword},
		{name: "duplicate email", userName: "Asha", email: "Taken@x.test", password: "password123", wantErr: ErrEmailExists},
		{name: "duplicate found on insert", userName: "Asha", email: "new@x.test", password: "password123", createErr: repository.ErrDuplicate, wantErr: ErrEmailExists},
		{name: "lookup fails", userName: "Asha", email: "new@x.test", password: "password123", getErr: errDB, wantErr: errDB},
		{name: "insert fails", userName: "Asha", email: "new@x.test", password: "password123", createErr: errDB, wantErr: errDB},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepo{
				users:     map[string]*model.User{"taken@x.test": {ID: 1}},
				getErr:    tt.getErr,
				createErr: tt.createErr,
			}

			result, err := newTestService(repo).
				Register(context.Background(), tt.userName, tt.email, tt.password)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			user := result.User
			if user.Email != "new@x.test" || user.Role != model.RoleUser {
				t.Errorf("email, role = %q, %q", user.Email, user.Role)
			}

			// The stored value must be a hash of the password, not the password.
			if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(tt.password)) != nil {
				t.Error("hash does not match the password")
			}
		})
	}
}

func TestLogin(t *testing.T) {
	// MinCost keeps the test fast; comparing works with any cost.
	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	errDB := errors.New("database is down")

	tests := []struct {
		name     string
		email    string
		password string
		getErr   error
		wantErr  error
	}{
		{name: "success", email: " ASHA@x.test ", password: "password123"},
		{name: "wrong password", email: "asha@x.test", password: "password124", wantErr: ErrInvalidCreds},
		{name: "unknown email", email: "ghost@x.test", password: "password123", wantErr: ErrInvalidCreds},
		{name: "lookup fails", email: "asha@x.test", password: "password123", getErr: errDB, wantErr: errDB},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepo{
				users: map[string]*model.User{
					"asha@x.test": {ID: 7, Role: model.RoleUser, PasswordHash: string(hash)},
				},
				getErr: tt.getErr,
			}

			result, err := newTestService(repo).
				Login(context.Background(), tt.email, tt.password)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			claims, err := token.Validate(result.Token, testSecret)
			if err != nil {
				t.Fatalf("validate token: %v", err)
			}

			if claims.Subject != "7" || claims.UserID != 7 || claims.Role != model.RoleUser {
				t.Errorf("claims = %+v", claims)
			}

			if ttl := claims.ExpiresAt.Sub(claims.IssuedAt.Time); ttl != token.AccessTokenTTL {
				t.Errorf("token lifetime = %v, want %v", ttl, token.AccessTokenTTL)
			}
		})
	}
}

func TestRefreshAndLogout(t *testing.T) {
	ctx := context.Background()
	users := &fakeUserRepo{users: map[string]*model.User{}}
	tokens := fakeTokenRepo{}

	s := NewAuthService(users, tokens, testSecret)
	s.bcryptCost = bcrypt.MinCost

	first, err := s.Register(ctx, "Asha", "asha@x.test", "password123")
	if err != nil {
		t.Fatal(err)
	}

	if _, stored := tokens[first.RefreshToken]; stored {
		t.Fatal("the raw refresh token was stored")
	}

	second, err := s.Refresh(ctx, first.RefreshToken)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}

	if second.RefreshToken == first.RefreshToken {
		t.Error("refresh token was not rotated")
	}

	if _, err := s.Refresh(ctx, first.RefreshToken); !errors.Is(err, ErrInvalidRefresh) {
		t.Errorf("reusing the old token: error = %v", err)
	}

	if err := s.Logout(ctx, second.RefreshToken); err != nil {
		t.Fatalf("logout: %v", err)
	}

	if _, err := s.Refresh(ctx, second.RefreshToken); !errors.Is(err, ErrInvalidRefresh) {
		t.Errorf("refresh after logout: error = %v", err)
	}

	expired := "expired-token"
	tokens[hashToken(expired)] = &model.RefreshToken{UserID: 7, ExpiresAt: time.Now().Add(-time.Minute)}

	if _, err := s.Refresh(ctx, expired); !errors.Is(err, ErrInvalidRefresh) {
		t.Errorf("expired token: error = %v", err)
	}
}
