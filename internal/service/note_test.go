package service

import (
	"context"
	"errors"
	"testing"

	"notes-api/internal/model"
	"notes-api/internal/repository"
)

const (
	ownerID = 1
	otherID = 2
)

// fakeNoteRepo holds a single note owned by ownerID.
type fakeNoteRepo struct {
	repository.NoteRepository

	note    *model.Note
	changed bool
}

func (f *fakeNoteRepo) GetByID(_ context.Context, id uint) (*model.Note, error) {
	if f.note == nil || f.note.ID != id {
		return nil, repository.ErrNotFound
	}

	return f.note, nil
}

func (f *fakeNoteRepo) GetByIDForUser(ctx context.Context, id, _ uint) (*model.Note, error) {
	return f.GetByID(ctx, id)
}

func (f *fakeNoteRepo) UpdateForUser(context.Context, *model.Note, uint) error {
	f.changed = true
	return nil
}

func (f *fakeNoteRepo) DeleteForUser(context.Context, uint, uint) error {
	f.changed = true
	return nil
}

func TestNoteOwnership(t *testing.T) {
	update := func(s *NoteService, noteID, userID uint, _ string) error {
		_, err := s.Update(context.Background(), noteID, userID, "New title", "", "")
		return err
	}
	remove := func(s *NoteService, noteID, userID uint, role string) error {
		return s.Delete(context.Background(), noteID, userID, role)
	}

	tests := []struct {
		name    string
		action  func(*NoteService, uint, uint, string) error
		noteID  uint
		userID  uint
		role    string
		wantErr error
	}{
		{name: "owner updates", action: update, noteID: 10, userID: ownerID, role: model.RoleUser},
		{name: "other user updates", action: update, noteID: 10, userID: otherID, role: model.RoleUser, wantErr: ErrForbidden},
		{name: "admin updates", action: update, noteID: 10, userID: otherID, role: model.RoleAdmin, wantErr: ErrForbidden},
		{name: "update missing note", action: update, noteID: 99, userID: ownerID, role: model.RoleUser, wantErr: ErrNoteNotFound},
		{name: "owner deletes", action: remove, noteID: 10, userID: ownerID, role: model.RoleUser},
		{name: "other user deletes", action: remove, noteID: 10, userID: otherID, role: model.RoleUser, wantErr: ErrForbidden},
		{name: "admin deletes", action: remove, noteID: 10, userID: otherID, role: model.RoleAdmin},
		{name: "delete missing note", action: remove, noteID: 99, userID: ownerID, role: model.RoleUser, wantErr: ErrNoteNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeNoteRepo{note: &model.Note{ID: 10, UserID: ownerID}}

			err := tt.action(NewNoteService(repo), tt.noteID, tt.userID, tt.role)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			// A refused request must not touch the data.
			if repo.changed != (tt.wantErr == nil) {
				t.Errorf("changed = %v", repo.changed)
			}
		})
	}
}

type createRepo struct {
	repository.NoteRepository
	saved *model.Note
}

func (r *createRepo) Create(_ context.Context, note *model.Note) error {
	r.saved = note
	return nil
}

func TestCreateValidation(t *testing.T) {
	tests := []struct {
		name         string
		title        string
		priority     string
		wantTitle    string
		wantPriority string
		wantErr      error
	}{
		{name: "trimmed, default priority", title: "  Hi  ", wantTitle: "Hi", wantPriority: "medium"},
		{name: "keeps priority", title: "Hi", priority: "low", wantTitle: "Hi", wantPriority: "low"},
		{name: "two non-English characters", title: "日記", wantTitle: "日記", wantPriority: "medium"},
		{name: "empty", title: "", wantErr: ErrInvalidTitle},
		{name: "only spaces", title: "     ", wantErr: ErrInvalidTitle},
		{name: "one character", title: " a ", wantErr: ErrInvalidTitle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &createRepo{}

			note, err := NewNoteService(repo).Create(context.Background(), ownerID, tt.title, "", tt.priority)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if repo.saved != nil {
					t.Error("an invalid note was saved")
				}
				return
			}

			if note.Title != tt.wantTitle || note.Priority != tt.wantPriority || note.UserID != ownerID {
				t.Errorf("note = %+v", note)
			}
		})
	}
}
