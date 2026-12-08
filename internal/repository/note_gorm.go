package repository

import (
	"context"
	"errors"
	"notes-api/internal/model"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GormNoteRepository struct {
	db *gorm.DB
}

func NewGormNoteRepository(db *gorm.DB) *GormNoteRepository {
	return &GormNoteRepository{
		db: db,
	}
}

func (r *GormNoteRepository) Create(
	ctx context.Context,
	note *model.Note,
) error {
	return r.db.WithContext(ctx).Create(note).Error
}

func (r *GormNoteRepository) GetByID(
	ctx context.Context,
	noteID uint,
) (*model.Note, error) {
	var note model.Note

	err := r.db.WithContext(ctx).First(&note, noteID).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return &note, nil
}

func (r *GormNoteRepository) GetByIDForUser(
	ctx context.Context,
	noteID, userID uint,
) (*model.Note, error) {
	var note model.Note

	err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", noteID, userID).
		First(&note).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return &note, nil
}

func (r *GormNoteRepository) GetAllByUser(
	ctx context.Context,
	userID uint,
	q NoteQuery,
) ([]model.Note, error) {
	var notes []model.Note

	query := r.db.WithContext(ctx).
		Where("user_id = ?", userID)

	if q.Title != "" {
		// The value is sent as a parameter (?), never glued into the SQL.
		query = query.Where("title ILIKE ?", "%"+escapeLike(q.Title)+"%")
	}

	// A column name cannot be sent as a ? parameter. clause.OrderByColumn
	// quotes it, and the service has already checked it against a list.
	err := query.
		Order(clause.OrderByColumn{Column: clause.Column{Name: q.SortBy}, Desc: q.Desc}).
		// Equal values keep a stable order.
		Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: q.Desc}).
		Find(&notes).Error

	return notes, err
}

func (r *GormNoteRepository) UpdateForUser(
	ctx context.Context,
	note *model.Note,
	userID uint,
) error {
	result := r.db.WithContext(ctx).
		Model(&model.Note{}).
		Where("id = ? AND user_id = ?", note.ID, userID).
		Updates(map[string]any{
			"title":    note.Title,
			"body":     note.Body,
			"priority": note.Priority,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *GormNoteRepository) DeleteForUser(
	ctx context.Context,
	noteID, userID uint,
) error {
	result := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", noteID, userID).
		Delete(&model.Note{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

// escapeLike makes %, _ and \ match literally. Without it, searching for
// "%" would match every title.
func escapeLike(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}
