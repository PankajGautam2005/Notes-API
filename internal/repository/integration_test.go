package repository_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"notes-api/internal/database"
	"notes-api/internal/model"
	"notes-api/internal/repository"
	"notes-api/internal/testdb"

	"gorm.io/gorm"
)

var ctx = context.Background()

func setup(t *testing.T) (*gorm.DB, *model.User) {
	t.Helper()

	db, _ := testdb.New(t)
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}

	user := &model.User{Name: "A", Email: "a@x.test", PasswordHash: "hash"}
	if err := repository.NewGormUserRepository(db).Create(ctx, user); err != nil {
		t.Fatal(err)
	}

	return db, user
}

func wantErr(t *testing.T, what string, got, want error) {
	t.Helper()

	if !errors.Is(got, want) {
		t.Fatalf("%s: error = %v, want %v", what, got, want)
	}
}

func TestUserRepository(t *testing.T) {
	db, user := setup(t)
	users := repository.NewGormUserRepository(db)

	err := users.Create(ctx, &model.User{Name: "B", Email: user.Email, PasswordHash: "hash"})
	wantErr(t, "duplicate email", err, repository.ErrDuplicate)

	found, err := users.GetByEmail(ctx, user.Email)
	wantErr(t, "by email", err, nil)
	if found.ID != user.ID || found.Role != model.RoleUser {
		t.Errorf("found = %+v", found)
	}

	_, err = users.GetByID(ctx, user.ID)
	wantErr(t, "by id", err, nil)

	_, err = users.GetByEmail(ctx, "nobody@x.test")
	wantErr(t, "unknown email", err, repository.ErrNotFound)
	_, err = users.GetByID(ctx, 999)
	wantErr(t, "unknown id", err, repository.ErrNotFound)

	all, err := users.List(ctx)
	wantErr(t, "list", err, nil)
	if len(all) != 1 {
		t.Errorf("users = %d, want 1", len(all))
	}
}

func TestNoteRepository(t *testing.T) {
	db, user := setup(t)
	notes := repository.NewGormNoteRepository(db)
	stranger := user.ID + 1

	for _, title := range []string{"Buy MILK", "100% done", "Apples"} {
		wantErr(t, "create", notes.Create(ctx, &model.Note{UserID: user.ID, Title: title}), nil)
	}

	list := func(owner uint, q repository.NoteQuery) []string {
		found, err := notes.GetAllByUser(ctx, owner, q)
		wantErr(t, "list", err, nil)

		titles := []string{}
		for _, note := range found {
			titles = append(titles, note.Title)
		}
		return titles
	}

	newest := repository.NoteQuery{SortBy: "created_at", Desc: true}
	tests := []struct {
		name  string
		owner uint
		query repository.NoteQuery
		want  []string
	}{
		{name: "newest first", owner: user.ID, query: newest, want: []string{"Apples", "100% done", "Buy MILK"}},
		{name: "search ignores case", owner: user.ID, query: repository.NoteQuery{Title: "milk", SortBy: "title"}, want: []string{"Buy MILK"}},
		{name: "percent is literal", owner: user.ID, query: repository.NoteQuery{Title: "%", SortBy: "title"}, want: []string{"100% done"}},
		{name: "sort by title", owner: user.ID, query: repository.NoteQuery{SortBy: "title"}, want: []string{"100% done", "Apples", "Buy MILK"}},
		{name: "someone else sees nothing", owner: stranger, query: newest, want: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := list(tt.owner, tt.query); !slices.Equal(got, tt.want) {
				t.Errorf("titles = %q, want %q", got, tt.want)
			}
		})
	}

	note, err := notes.GetByID(ctx, 1)
	wantErr(t, "get", err, nil)

	note.Title = "Changed"
	wantErr(t, "stranger update", notes.UpdateForUser(ctx, note, stranger), repository.ErrNotFound)
	wantErr(t, "owner update", notes.UpdateForUser(ctx, note, user.ID), nil)

	_, err = notes.GetByIDForUser(ctx, note.ID, stranger)
	wantErr(t, "stranger read", err, repository.ErrNotFound)

	saved, err := notes.GetByIDForUser(ctx, note.ID, user.ID)
	wantErr(t, "owner read", err, nil)
	if saved.Title != "Changed" {
		t.Errorf("title = %q", saved.Title)
	}

	wantErr(t, "stranger delete", notes.DeleteForUser(ctx, note.ID, stranger), repository.ErrNotFound)
	wantErr(t, "owner delete", notes.DeleteForUser(ctx, note.ID, user.ID), nil)

	_, err = notes.GetByID(ctx, note.ID)
	wantErr(t, "after delete", err, repository.ErrNotFound)
}

func TestRefreshTokenRepository(t *testing.T) {
	db, user := setup(t)
	tokens := repository.NewGormRefreshTokenRepository(db)

	add := func(hash string, ttl time.Duration) {
		err := tokens.Create(ctx, &model.RefreshToken{UserID: user.ID, TokenHash: hash, ExpiresAt: time.Now().Add(ttl)})
		wantErr(t, "create", err, nil)
	}
	add("live", time.Hour)
	add("expired", -time.Hour)
	add("logged-out", time.Hour)

	used, err := tokens.Consume(ctx, "live")
	wantErr(t, "first use", err, nil)
	if used.UserID != user.ID {
		t.Errorf("user id = %d, want %d", used.UserID, user.ID)
	}

	wantErr(t, "revoke", tokens.Revoke(ctx, "logged-out"), nil)

	for _, hash := range []string{"live", "expired", "logged-out", "unknown"} {
		_, err := tokens.Consume(ctx, hash)
		wantErr(t, hash, err, repository.ErrNotFound)
	}
}
