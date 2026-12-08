package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/mail"
	"notes-api/internal/model"
	"notes-api/internal/repository"
	"strings"
	"sync"
	"time"

	"notes-api/internal/platform/token"

	"golang.org/x/crypto/bcrypt"
)

const (
	defaultBcryptCost = 12

	minPasswordBytes = 8
	maxPasswordBytes = 72 // bcrypt cannot hash anything longer

	refreshTokenTTL = 7 * 24 * time.Hour
)

var (
	ErrInvalidInput    = errors.New("invalid input")
	ErrInvalidPassword = errors.New("must be 8 to 72 bytes long")
	ErrEmailExists     = errors.New("email already registered")
	ErrInvalidCreds    = errors.New("invalid email or password")
	ErrInvalidRefresh  = errors.New("invalid refresh token")
)

type AuthService struct {
	repo      repository.UserRepository
	tokens    repository.RefreshTokenRepository
	jwtSecret string
	// bcryptCost is always 12 in the app; tests lower it to run quickly.
	bcryptCost int
	// dummyHash is compared against when an email is unknown, so that login
	// takes about as long whether or not the account exists. It is created
	// on first use and then reused.
	dummyHash func() []byte
}

type AuthResult struct {
	User         model.User `json:"user"`
	Token        string     `json:"token"` // access token
	RefreshToken string     `json:"refresh_token"`
}

func NewAuthService(
	repo repository.UserRepository,
	tokens repository.RefreshTokenRepository,
	jwtSecret string,
) *AuthService {
	s := &AuthService{
		repo:       repo,
		tokens:     tokens,
		jwtSecret:  jwtSecret,
		bcryptCost: defaultBcryptCost,
	}

	s.dummyHash = sync.OnceValue(func() []byte {
		// This cannot fail: the input is short and the cost is valid.
		hash, _ := bcrypt.GenerateFromPassword([]byte("dummy password"), s.bcryptCost)
		return hash
	})

	return s
}

func (s *AuthService) Register(
	ctx context.Context,
	name, email, password string,
) (*AuthResult, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))

	if name == "" {
		return nil, ErrInvalidInput
	}

	// len counts bytes, which is what bcrypt's limit is measured in.
	if len(password) < minPasswordBytes || len(password) > maxPasswordBytes {
		return nil, ErrInvalidPassword
	}

	// ParseAddress also accepts "Name <a@b.com>", so require a bare address.
	if address, err := mail.ParseAddress(email); err != nil || address.Address != email {
		return nil, ErrInvalidInput
	}

	existing, err := s.repo.GetByEmail(ctx, email)

	if err == nil && existing != nil {
		return nil, ErrEmailExists
	}

	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		s.bcryptCost,
	)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(hashedPassword),
		Role:         model.RoleUser,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		// Another request may have taken the email since the check above.
		// The database's unique index is what really guarantees it.
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, ErrEmailExists
		}

		return nil, err
	}

	return s.issueTokens(ctx, user)
}

func (s *AuthService) Login(
	ctx context.Context,
	email, password string,
) (*AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			// The result is ignored; this only spends the same time.
			_ = bcrypt.CompareHashAndPassword(s.dummyHash(), []byte(password))
			return nil, ErrInvalidCreds
		}
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)
	if err != nil {
		return nil, ErrInvalidCreds
	}

	return s.issueTokens(ctx, user)
}

// Refresh swaps a refresh token for a new pair. The old one stops working
// ("rotation").
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*AuthResult, error) {
	used, err := s.tokens.Consume(ctx, hashToken(refreshToken))
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrInvalidRefresh
	}
	if err != nil {
		return nil, err
	}

	// Load the user again so a changed role takes effect.
	user, err := s.repo.GetByID(ctx, used.UserID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrInvalidRefresh
	}
	if err != nil {
		return nil, err
	}

	return s.issueTokens(ctx, user)
}

// Logout revokes the refresh token.
func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	return s.tokens.Revoke(ctx, hashToken(refreshToken))
}

func (s *AuthService) Me(ctx context.Context, userID uint) (*model.User, error) {
	return s.repo.GetByID(ctx, userID)
}

func (s *AuthService) ListUsers(ctx context.Context) ([]model.User, error) {
	return s.repo.List(ctx)
}

func (s *AuthService) issueTokens(ctx context.Context, user *model.User) (*AuthResult, error) {
	accessToken, err := token.Generate(user.ID, user.Role, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	// A refresh token is just a long random string; it carries no data.
	// rand.Text returns at least 128 bits of randomness.
	refreshToken := rand.Text()

	err = s.tokens.Create(ctx, &model.RefreshToken{
		UserID:    user.ID,
		TokenHash: hashToken(refreshToken),
		ExpiresAt: time.Now().Add(refreshTokenTTL),
	})
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		User:         *user,
		Token:        accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// hashToken uses SHA-256 rather than bcrypt: the token is already random, so
// it cannot be guessed, and we need to look it up by its hash.
func hashToken(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
