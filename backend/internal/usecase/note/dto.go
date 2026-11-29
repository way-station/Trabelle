package note

import (
	"time"

	"github.com/google/uuid"
	domain "github.com/way-station/Trabelle/internal/domain/note"
)

type NoteDto struct {
	ID        uuid.UUID
	PinID     uuid.UUID
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewNoteDto(note *domain.Note) *NoteDto {
	return &NoteDto{
		ID:        note.ID,
		PinID:     note.PinID,
		Content:   note.Content,
		CreatedAt: note.CreatedAt,
		UpdatedAt: note.UpdatedAt,
	}
}

func NewNoteDtos(notes []*domain.Note) []*NoteDto {
	dtos := make([]*NoteDto, len(notes))
	for i, note := range notes {
		dtos[i] = NewNoteDto(note)
	}
	return dtos
}
