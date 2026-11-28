package note

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	domain "github.com/way-station/Trabelle/internal/domain/note"
	pindomain "github.com/way-station/Trabelle/internal/domain/pin"
)

type UseCase struct {
	repo    domain.Repository
	pinRepo pindomain.Repository
}

func New(repo domain.Repository, pinRepo pindomain.Repository) *UseCase {
	return &UseCase{repo: repo, pinRepo: pinRepo}
}

type CreateInput struct {
	PlanID  uuid.UUID
	PinID   uuid.UUID
	Content string
}

type UpdateInput struct {
	Content string
}

// ensurePinInPlan returns pindomain.ErrNotFound unless pinID belongs to
// planID. Notes are only addressed by pin, so without this check a member
// of one plan could reach notes of another plan's pins.
func (useCase *UseCase) ensurePinInPlan(ctx context.Context, planID, pinID uuid.UUID) error {
	if _, err := useCase.pinRepo.FindByID(ctx, planID, pinID); err != nil {
		return err
	}
	return nil
}

func (useCase *UseCase) CreateNote(ctx context.Context, input CreateInput) (*NoteDto, error) {
	if err := useCase.ensurePinInPlan(ctx, input.PlanID, input.PinID); err != nil {
		return nil, err
	}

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

func (useCase *UseCase) UpdateNote(ctx context.Context, planID, pinID, noteID uuid.UUID, input UpdateInput) (*NoteDto, error) {
	if err := useCase.ensurePinInPlan(ctx, planID, pinID); err != nil {
		return nil, err
	}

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

func (useCase *UseCase) DeleteNote(ctx context.Context, planID, pinID, noteID uuid.UUID) error {
	if err := useCase.ensurePinInPlan(ctx, planID, pinID); err != nil {
		return err
	}

	return useCase.repo.Delete(ctx, pinID, noteID)
}

func (useCase *UseCase) ListNotes(ctx context.Context, pinID uuid.UUID) ([]*NoteDto, error) {
	notes, err := useCase.repo.FindByPinID(ctx, pinID)
	if err != nil {
		return nil, err
	}
	return NewNoteDtos(notes), nil
}
