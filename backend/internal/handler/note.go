package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	domain "github.com/way-station/Trabelle/internal/domain/note"
	pindomain "github.com/way-station/Trabelle/internal/domain/pin"
	noteuc "github.com/way-station/Trabelle/internal/usecase/note"
)

type NoteHandler struct {
	useCase *noteuc.UseCase
}

func NewNoteHandler(useCase *noteuc.UseCase) *NoteHandler {
	return &NoteHandler{useCase: useCase}
}

type createNoteRequest struct {
	Content string `json:"content"`
}

type updateNoteRequest struct {
	Content string `json:"content"`
}

type noteResponse struct {
	ID        string `json:"id"`
	PinID     string `json:"pin_id"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func toNoteResponse(note *noteuc.NoteDto) noteResponse {
	return noteResponse{
		ID:        note.ID.String(),
		PinID:     note.PinID.String(),
		Content:   note.Content,
		CreatedAt: note.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: note.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (noteHandler *NoteHandler) Create(rw http.ResponseWriter, req *http.Request) {
	planID, err := uuid.Parse(chi.URLParam(req, "plan_id"))
	if err != nil {
		writeError(rw, http.StatusBadRequest, "invalid plan_id")
		return
	}
	pinID, err := uuid.Parse(chi.URLParam(req, "pin_id"))
	if err != nil {
		writeError(rw, http.StatusBadRequest, "invalid pin_id")
		return
	}

	var body createNoteRequest
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil || body.Content == "" {
		writeError(rw, http.StatusBadRequest, "invalid request body")
		return
	}

	note, err := noteHandler.useCase.CreateNote(req.Context(), noteuc.CreateInput{
		PlanID:  planID,
		PinID:   pinID,
		Content: body.Content,
	})
	if errors.Is(err, pindomain.ErrNotFound) {
		writeError(rw, http.StatusNotFound, "pin not found")
		return
	}
	if err != nil {
		writeError(rw, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(rw, http.StatusCreated, toNoteResponse(note))
}

func (noteHandler *NoteHandler) Update(rw http.ResponseWriter, req *http.Request) {
	planID, err := uuid.Parse(chi.URLParam(req, "plan_id"))
	if err != nil {
		writeError(rw, http.StatusBadRequest, "invalid plan_id")
		return
	}
	pinID, err := uuid.Parse(chi.URLParam(req, "pin_id"))
	if err != nil {
		writeError(rw, http.StatusBadRequest, "invalid pin_id")
		return
	}
	noteID, err := uuid.Parse(chi.URLParam(req, "note_id"))
	if err != nil {
		writeError(rw, http.StatusBadRequest, "invalid note_id")
		return
	}

	var body updateNoteRequest
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil || body.Content == "" {
		writeError(rw, http.StatusBadRequest, "invalid request body")
		return
	}

	note, err := noteHandler.useCase.UpdateNote(req.Context(), planID, pinID, noteID, noteuc.UpdateInput{Content: body.Content})
	if errors.Is(err, pindomain.ErrNotFound) {
		writeError(rw, http.StatusNotFound, "pin not found")
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		writeError(rw, http.StatusNotFound, "note not found")
		return
	}
	if err != nil {
		writeError(rw, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(rw, http.StatusOK, toNoteResponse(note))
}

func (noteHandler *NoteHandler) Delete(rw http.ResponseWriter, req *http.Request) {
	planID, err := uuid.Parse(chi.URLParam(req, "plan_id"))
	if err != nil {
		writeError(rw, http.StatusBadRequest, "invalid plan_id")
		return
	}
	pinID, err := uuid.Parse(chi.URLParam(req, "pin_id"))
	if err != nil {
		writeError(rw, http.StatusBadRequest, "invalid pin_id")
		return
	}
	noteID, err := uuid.Parse(chi.URLParam(req, "note_id"))
	if err != nil {
		writeError(rw, http.StatusBadRequest, "invalid note_id")
		return
	}

	if err := noteHandler.useCase.DeleteNote(req.Context(), planID, pinID, noteID); errors.Is(err, pindomain.ErrNotFound) {
		writeError(rw, http.StatusNotFound, "pin not found")
		return
	} else if errors.Is(err, domain.ErrNotFound) {
		writeError(rw, http.StatusNotFound, "note not found")
		return
	} else if err != nil {
		writeError(rw, http.StatusInternalServerError, "internal server error")
		return
	}

	rw.WriteHeader(http.StatusNoContent)
}
