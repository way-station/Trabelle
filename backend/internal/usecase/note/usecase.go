package note

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	domain "github.com/way-station/Trabelle/internal/domain/note"
)

type UseCase struct {
	repo domain.Repository
}

func New(repo domain.Repository) *UseCase {
	return &UseCase{repo: repo}
}

type CreateInput struct {
	PinID   uuid.UUID
	Content string
}

type UpdateInput struct {
	Content string
}

func (useCase *UseCase) CreateNote(ctx context.Context, input CreateInput) (*NoteDto, error) {
	note := &domain.Note{
		ID:      uuid.New(),
		PinID:   input.PinID,
		Content: input.Content,
	}
	if err := useCase.repo.Create(ctx, note); err != nil {
		return nil, fmt.Errorf("create note: %w", err)
	}
	return NewNoteDto(note), nil
}

func (useCase *UseCase) UpdateNote(ctx context.Context, pinID, noteID uuid.UUID, input UpdateInput) (*NoteDto, error) {
	note, err := useCase.repo.FindByID(ctx, pinID, noteID)
	if err != nil {
		return nil, err
	}
	note.Content = input.Content
	if err := useCase.repo.Update(ctx, note); err != nil {
		return nil, fmt.Errorf("update note: %w", err)
	}
	return NewNoteDto(note), nil
}

func (useCase *UseCase) DeleteNote(ctx context.Context, pinID, noteID uuid.UUID) error {
	return useCase.repo.Delete(ctx, pinID, noteID)
}

func (useCase *UseCase) ListNotes(ctx context.Context, pinID uuid.UUID) ([]*NoteDto, error) {
	notes, err := useCase.repo.FindByPinID(ctx, pinID)
	if err != nil {
		return nil, err
	}
	return NewNoteDtos(notes), nil
}
