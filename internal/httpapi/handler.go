package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strconv"

	"go-mcp/internal/note"
)

type NoteService interface {
	Create(
		ctx context.Context,
		title string,
		content string,
	) (*note.Note, error)

	List(ctx context.Context) ([]*note.Note, error)
	Get(ctx context.Context, id int64) (*note.Note, error)
	Delete(ctx context.Context, id int64) error
	Update(
		ctx context.Context,
		id int64,
		title *string,
		content *string,
	) (*note.Note, error)
}

type Handler struct {
	service      NoteService
	maxBodyBytes int64
}

const DefaultMaxBodyBytes int64 = 1 << 20

var errRequestBodyTooLarge = errors.New("request body too large")

type Option func(*Handler)

func WithMaxBodyBytes(maxBodyBytes int64) Option {
	return func(handler *Handler) {
		if maxBodyBytes > 0 {
			handler.maxBodyBytes = maxBodyBytes
		}
	}
}

func NewHandler(service NoteService, options ...Option) *Handler {
	handler := &Handler{
		service:      service,
		maxBodyBytes: DefaultMaxBodyBytes,
	}

	for _, option := range options {
		option(handler)
	}

	return handler
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /notes", h.CreateNote)
	mux.HandleFunc("GET /notes", h.ListNotes)
	mux.HandleFunc("GET /notes/{id}", h.GetNote)
	mux.HandleFunc("DELETE /notes/{id}", h.DeleteNote)
	mux.HandleFunc("PATCH /notes/{id}", h.UpdateNote)
}

type createNoteRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type noteResponse struct {
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type updateNoteRequest struct {
	Title   *string `json:"title"`
	Content *string `json:"content"`
}

func (h *Handler) CreateNote(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !hasJSONContentType(r) {
		writeJSON(
			w,
			http.StatusUnsupportedMediaType,
			errorResponse{Error: "Content-Type must be application/json"},
		)
		return
	}

	var request createNoteRequest

	err := h.decodeJSON(w, r, &request)
	if err != nil {
		if errors.Is(err, errRequestBodyTooLarge) {
			writeJSON(
				w,
				http.StatusRequestEntityTooLarge,
				errorResponse{Error: "request body too large"},
			)
			return
		}

		writeJSON(
			w,
			http.StatusBadRequest,
			errorResponse{Error: "invalid request body"},
		)
		return
	}

	createdNote, err := h.service.Create(
		r.Context(),
		request.Title,
		request.Content,
	)
	if err != nil {
		if isValidationError(err) {
			writeJSON(
				w,
				http.StatusBadRequest,
				errorResponse{Error: validationMessage(err)},
			)
			return
		}

		log.Printf("create note: %v", err)

		writeJSON(
			w,
			http.StatusInternalServerError,
			errorResponse{Error: "internal server error"},
		)
		return
	}

	writeJSON(
		w,
		http.StatusCreated,
		toNoteResponse(createdNote),
	)
}

func (h *Handler) ListNotes(
	w http.ResponseWriter,
	r *http.Request,
) {
	notes, err := h.service.List(r.Context())
	if err != nil {
		log.Printf("list notes: %v", err)

		writeJSON(
			w,
			http.StatusInternalServerError,
			errorResponse{Error: "internal server error"},
		)
		return
	}

	response := make([]noteResponse, 0, len(notes))

	for _, currentNote := range notes {
		response = append(
			response,
			toNoteResponse(currentNote),
		)
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) GetNote(
	w http.ResponseWriter,
	r *http.Request,
) {
	rawID := r.PathValue("id")

	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(
			w,
			http.StatusBadRequest,
			errorResponse{Error: "invalid note id"},
		)
		return
	}

	foundNote, err := h.service.Get(r.Context(), id)
	if errors.Is(err, note.ErrNotFound) {
		writeJSON(
			w,
			http.StatusNotFound,
			errorResponse{Error: "note not found"},
		)
		return
	}

	if err != nil {
		log.Printf("get note %d: %v", id, err)

		writeJSON(
			w,
			http.StatusInternalServerError,
			errorResponse{Error: "internal server error"},
		)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		toNoteResponse(foundNote),
	)
}

func (h *Handler) DeleteNote(
	w http.ResponseWriter,
	r *http.Request,
) {
	rawID := r.PathValue("id")

	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(
			w,
			http.StatusBadRequest,
			errorResponse{Error: "invalid note id"},
		)
		return
	}

	err = h.service.Delete(r.Context(), id)
	if errors.Is(err, note.ErrNotFound) {
		writeJSON(
			w,
			http.StatusNotFound,
			errorResponse{Error: "note not found"},
		)
		return
	}

	if err != nil {
		log.Printf("delete note %d: %v", id, err)

		writeJSON(
			w,
			http.StatusInternalServerError,
			errorResponse{Error: "internal server error"},
		)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateNote(
	w http.ResponseWriter,
	r *http.Request,
) {
	rawID := r.PathValue("id")

	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(
			w,
			http.StatusBadRequest,
			errorResponse{Error: "invalid note id"},
		)
		return
	}

	var request updateNoteRequest

	if !hasJSONContentType(r) {
		writeJSON(
			w,
			http.StatusUnsupportedMediaType,
			errorResponse{Error: "Content-Type must be application/json"},
		)
		return
	}

	err = h.decodeJSON(w, r, &request)
	if err != nil {
		if errors.Is(err, errRequestBodyTooLarge) {
			writeJSON(
				w,
				http.StatusRequestEntityTooLarge,
				errorResponse{Error: "request body too large"},
			)
			return
		}

		writeJSON(
			w,
			http.StatusBadRequest,
			errorResponse{Error: "invalid request body"},
		)
		return
	}

	updatedNote, err := h.service.Update(
		r.Context(),
		id,
		request.Title,
		request.Content,
	)

	if errors.Is(err, note.ErrNoFieldsToUpdate) {
		writeJSON(
			w,
			http.StatusBadRequest,
			errorResponse{
				Error: "at least one field is required",
			},
		)
		return
	}

	if isValidationError(err) {
		writeJSON(
			w,
			http.StatusBadRequest,
			errorResponse{Error: validationMessage(err)},
		)
		return
	}

	if errors.Is(err, note.ErrNotFound) {
		writeJSON(
			w,
			http.StatusNotFound,
			errorResponse{Error: "note not found"},
		)
		return
	}

	if err != nil {
		log.Printf("update note %d: %v", id, err)

		writeJSON(
			w,
			http.StatusInternalServerError,
			errorResponse{Error: "internal server error"},
		)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		toNoteResponse(updatedNote),
	)
}

func (h *Handler) decodeJSON(
	w http.ResponseWriter,
	r *http.Request,
	destination any,
) error {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxBodyBytes)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			return errRequestBodyTooLarge
		}

		return err
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			return errRequestBodyTooLarge
		}

		return errors.New("request body must contain one JSON object")
	}

	return nil
}

func hasJSONContentType(r *http.Request) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return err == nil && mediaType == "application/json"
}

func isValidationError(err error) bool {
	return errors.Is(err, note.ErrTitleRequired) ||
		errors.Is(err, note.ErrTitleTooLong) ||
		errors.Is(err, note.ErrContentTooLong)
}

func validationMessage(err error) string {
	switch {
	case errors.Is(err, note.ErrTitleRequired):
		return note.ErrTitleRequired.Error()
	case errors.Is(err, note.ErrTitleTooLong):
		return note.ErrTitleTooLong.Error()
	case errors.Is(err, note.ErrContentTooLong):
		return note.ErrContentTooLong.Error()
	default:
		return "invalid note"
	}
}

func toNoteResponse(currentNote *note.Note) noteResponse {
	return noteResponse{
		ID:      currentNote.ID(),
		Title:   currentNote.Title(),
		Content: currentNote.Content(),
	}
}

func writeJSON(
	w http.ResponseWriter,
	statusCode int,
	value any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	err := json.NewEncoder(w).Encode(value)
	if err != nil {
		log.Printf("encode JSON response: %v", err)
	}
}
