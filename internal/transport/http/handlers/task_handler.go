package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

type TaskHandler struct {
	usecase taskusecase.Usecase
}

func NewTaskHandler(usecase taskusecase.Usecase) *TaskHandler {
	return &TaskHandler{usecase: usecase}
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req taskMutationDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	scheduledFor, err := parseOptionalDate(req.ScheduledFor)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	recurrence, err := parseRecurrence(req.Recurrence)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	created, err := h.usecase.Create(r.Context(), taskusecase.CreateInput{
		Title:        req.Title,
		Description:  req.Description,
		Status:       req.Status,
		ScheduledFor: scheduledFor,
		Recurrence:   recurrence,
	})
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, newTaskDTO(created))
}

func (h *TaskHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	task, err := h.usecase.GetByID(r.Context(), id)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newTaskDTO(task))
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req taskMutationDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	scheduledFor, err := parseOptionalDate(req.ScheduledFor)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	recurrence, err := parseRecurrence(req.Recurrence)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	updated, err := h.usecase.Update(r.Context(), id, taskusecase.UpdateInput{
		Title:        req.Title,
		Description:  req.Description,
		Status:       req.Status,
		ScheduledFor: scheduledFor,
		Recurrence:   recurrence,
	})
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newTaskDTO(updated))
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.Delete(r.Context(), id); err != nil {
		writeUsecaseError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	filter, err := parseListFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	tasks, err := h.usecase.List(r.Context(), filter)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	response := make([]taskDTO, 0, len(tasks))
	for i := range tasks {
		response = append(response, newTaskDTO(&tasks[i]))
	}

	writeJSON(w, http.StatusOK, response)
}

func getIDFromRequest(r *http.Request) (int64, error) {
	rawID := mux.Vars(r)["id"]
	if rawID == "" {
		return 0, errors.New("missing task id")
	}

	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		return 0, errors.New("invalid task id")
	}

	if id <= 0 {
		return 0, errors.New("invalid task id")
	}

	return id, nil
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	return nil
}

func parseOptionalDate(raw *string) (*time.Time, error) {
	if raw == nil {
		return nil, nil
	}
	d, err := taskdomain.ParseDate(*raw)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func parseRecurrence(dto *recurrenceDTO) (*taskdomain.Recurrence, error) {
	if dto == nil {
		return nil, nil
	}

	r := &taskdomain.Recurrence{
		Type:       dto.Type,
		EveryNDays: dto.EveryNDays,
		DayOfMonth: dto.DayOfMonth,
		Parity:     dto.Parity,
	}
	if dto.StartDate != nil {
		d, err := taskdomain.ParseDate(*dto.StartDate)
		if err != nil {
			return nil, err
		}
		r.StartDate = d
	}
	if len(dto.Dates) > 0 {
		r.Dates = make([]time.Time, 0, len(dto.Dates))
		for _, s := range dto.Dates {
			d, err := taskdomain.ParseDate(s)
			if err != nil {
				return nil, err
			}
			r.Dates = append(r.Dates, d)
		}
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	if r.Type == taskdomain.RecurrenceNone {
		return nil, nil
	}
	return r, nil
}

func parseListFilter(r *http.Request) (taskusecase.ListFilter, error) {
	now := time.Now().UTC()
	defaultFrom := taskdomain.NormalizeDateUTC(now)
	defaultTo := defaultFrom.AddDate(0, 0, 30)

	rawFrom := r.URL.Query().Get("from")
	rawTo := r.URL.Query().Get("to")

	from := defaultFrom
	to := defaultTo

	if rawFrom != "" {
		parsed, err := taskdomain.ParseDate(rawFrom)
		if err != nil {
			return taskusecase.ListFilter{}, err
		}
		from = parsed
	}
	if rawTo != "" {
		parsed, err := taskdomain.ParseDate(rawTo)
		if err != nil {
			return taskusecase.ListFilter{}, err
		}
		to = parsed
	}
	if to.Before(from) {
		return taskusecase.ListFilter{}, errors.New("invalid range: to must be >= from")
	}

	return taskusecase.ListFilter{From: from, To: to}, nil
}

func writeUsecaseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, taskdomain.ErrNotFound):
		writeError(w, http.StatusNotFound, err)
	case errors.Is(err, taskusecase.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err)
	default:
		writeError(w, http.StatusInternalServerError, err)
	}
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{
		"error": err.Error(),
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(payload)
}
