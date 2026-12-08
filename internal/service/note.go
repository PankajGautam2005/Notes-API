package service

import (
	"context"
	"errors"
	"notes-api/internal/model"
	"notes-api/internal/repository"
	"strings"
	"unicode/utf8"
)

// cleanTitle trims spaces and then checks the length. The request tags run
// before trimming, so " a " would pass them without this check.
func cleanTitle(title string) (string, error) {
	title = strings.TrimSpace(title)

	if utf8.RuneCountInString(title) < 2 {
		return "", ErrInvalidTitle
	}

	return title, nil
}

func withDefaultPriority(priority string) string {
	if priority == "" {
		return model.PriorityMedium
	}

	return priority
}

type NoteService struct {
	repo repository.NoteRepository
}

func NewNoteService(repo repository.NoteRepository) *NoteService {
	return &NoteService{
		repo: repo,
	}
}

func (s *NoteService) Create(
	ctx context.Context,
	userID uint,
	title, body, priority string,
) (*model.Note, error) {
	title, err := cleanTitle(title)
	if err != nil {
		return nil, err
	}

	note := &model.Note{
		UserID:   userID,
		Title:    title,
		Body:     body,
		Priority: withDefaultPriority(priority),
	}

	if err := s.repo.Create(ctx, note); err != nil {
		return nil, err
	}

	return note, nil
}

func (s *NoteService) GetByID(
	ctx context.Context,
	noteID, userID uint,
) (*model.Note, error) {
	note, err := s.repo.GetByIDForUser(ctx, noteID, userID)

	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNoteNotFound
	}

	if err != nil {
		return nil, err
	}

	return note, nil
}

// GetAll lists the user's notes. Without sort and order, the newest come
// first.
func (s *NoteService) GetAll(
	ctx context.Context,
	userID uint,
	title, sort, order string,
) ([]model.Note, error) {
	query := repository.NoteQuery{Title: strings.TrimSpace(title)}

	// An allow-list: user input only ever chooses between these fixed values.
	switch sort {
	case "":
		query.SortBy = "created_at"
	case "created_at", "updated_at", "title":
		query.SortBy = sort
	default:
		return nil, ErrInvalidSort
	}

	switch order {
	case "", "desc":
		query.Desc = true
	case "asc":
		query.Desc = false
	default:
		return nil, ErrInvalidOrder
	}

	return s.repo.GetAllByUser(ctx, userID, query)
}

func (s *NoteService) Update(
	ctx context.Context,
	noteID, userID uint,
	title, body, priority string,
) (*model.Note, error) {
	title, err := cleanTitle(title)
	if err != nil {
		return nil, err
	}

	existing, err := s.find(ctx, noteID)
	if err != nil {
		return nil, err
	}

	// Admins may delete any note, but only the owner may edit one.
	if existing.UserID != userID {
		return nil, ErrForbidden
	}

	note := &model.Note{
		ID:       noteID,
		Title:    title,
		Body:     body,
		Priority: withDefaultPriority(priority),
	}

	if err := s.repo.UpdateForUser(ctx, note, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNoteNotFound
		}

		return nil, err
	}

	return s.GetByID(ctx, noteID, userID)
}

// Delete removes a note. The owner may delete it, and so may an admin.
func (s *NoteService) Delete(
	ctx context.Context,
	noteID, userID uint,
	role string,
) error {
	note, err := s.find(ctx, noteID)
	if err != nil {
		return err
	}

	if note.UserID != userID && role != model.RoleAdmin {
		return ErrForbidden
	}

	err = s.repo.DeleteForUser(ctx, noteID, note.UserID)

	if errors.Is(err, repository.ErrNotFound) {
		return ErrNoteNotFound
	}

	return err
}

// find loads a note whoever owns it, for permission checks.
func (s *NoteService) find(ctx context.Context, noteID uint) (*model.Note, error) {
	note, err := s.repo.GetByID(ctx, noteID)

	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNoteNotFound
	}

	return note, err
}
