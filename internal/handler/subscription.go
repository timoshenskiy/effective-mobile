package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/effective-mobile/subscriptions/internal/domain"
	"github.com/effective-mobile/subscriptions/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const maxBodyBytes = 1 << 20

type SubscriptionHandler struct {
	svc *service.SubscriptionService
}

func NewSubscriptionHandler(svc *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{svc: svc}
}

func (h *SubscriptionHandler) Register(r chi.Router) {
	r.Route("/subscriptions", func(r chi.Router) {
		r.Get("/total", h.total)
		r.Post("/", h.create)
		r.Get("/", h.list)
		r.Get("/{id}", h.get)
		r.Put("/{id}", h.update)
		r.Delete("/{id}", h.delete)
	})
}

// @Summary Создание подписки
// @Tags    subscriptions
// @Accept  json
// @Produce json
// @Param   payload body createSubscriptionRequest true "тело запроса"
// @Success 201 {object} domain.Subscription
// @Failure 400 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router  /subscriptions [post]
func (h *SubscriptionHandler) create(w http.ResponseWriter, r *http.Request) {
	var req createSubscriptionRequest
	if err := decodeBody(w, r, &req); err != nil {
		writeError(r.Context(), w, fmt.Errorf("%w: %s", domain.ErrInvalidInput, err.Error()))
		return
	}
	in := domain.CreateSubscriptionInput{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}
	sub, err := h.svc.Create(r.Context(), in)
	if err != nil {
		writeError(r.Context(), w, err)
		return
	}
	writeJSON(r.Context(), w, http.StatusCreated, sub)
}

// @Summary Получение подписки по ID
// @Tags    subscriptions
// @Produce json
// @Param   id path string true "UUID подписки"
// @Success 200 {object} domain.Subscription
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Router  /subscriptions/{id} [get]
func (h *SubscriptionHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(r.Context(), w, err)
		return
	}
	sub, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeError(r.Context(), w, err)
		return
	}
	writeJSON(r.Context(), w, http.StatusOK, sub)
}

// @Summary Обновление подписки
// @Tags    subscriptions
// @Accept  json
// @Produce json
// @Param   id      path string                    true "UUID подписки"
// @Param   payload body updateSubscriptionRequest true "тело запроса"
// @Success 200 {object} domain.Subscription
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Router  /subscriptions/{id} [put]
func (h *SubscriptionHandler) update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(r.Context(), w, err)
		return
	}
	var req updateSubscriptionRequest
	if err := decodeBody(w, r, &req); err != nil {
		writeError(r.Context(), w, fmt.Errorf("%w: %s", domain.ErrInvalidInput, err.Error()))
		return
	}
	in := domain.UpdateSubscriptionInput{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}
	sub, err := h.svc.Update(r.Context(), id, in)
	if err != nil {
		writeError(r.Context(), w, err)
		return
	}
	writeJSON(r.Context(), w, http.StatusOK, sub)
}

// @Summary Удаление подписки
// @Tags    subscriptions
// @Param   id path string true "UUID подписки"
// @Success 204 "No Content"
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Router  /subscriptions/{id} [delete]
func (h *SubscriptionHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(r.Context(), w, err)
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeError(r.Context(), w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// @Summary Список подписок
// @Tags    subscriptions
// @Produce json
// @Param   user_id      query string false "фильтр по UUID пользователя"
// @Param   service_name query string false "фильтр по названию сервиса"
// @Param   limit        query int    false "размер страницы (1..200, по умолчанию 50)"
// @Param   offset       query int    false "смещение (по умолчанию 0)"
// @Success 200 {array}  domain.Subscription
// @Failure 400 {object} errorResponse
// @Router  /subscriptions [get]
func (h *SubscriptionHandler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := domain.ListFilter{}

	if v := q.Get("user_id"); v != "" {
		uid, err := uuid.Parse(v)
		if err != nil {
			writeError(r.Context(), w, fmt.Errorf("%w: invalid user_id", domain.ErrInvalidInput))
			return
		}
		filter.UserID = &uid
	}
	if v := q.Get("service_name"); v != "" {
		filter.ServiceName = &v
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			writeError(r.Context(), w, fmt.Errorf("%w: invalid limit", domain.ErrInvalidInput))
			return
		}
		filter.Limit = n
	}
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			writeError(r.Context(), w, fmt.Errorf("%w: invalid offset", domain.ErrInvalidInput))
			return
		}
		filter.Offset = n
	}

	subs, err := h.svc.List(r.Context(), filter)
	if err != nil {
		writeError(r.Context(), w, err)
		return
	}
	writeJSON(r.Context(), w, http.StatusOK, subs)
}

// @Summary Сумма стоимости подписок за период
// @Tags    subscriptions
// @Produce json
// @Param   from         query string true  "период с, MM-YYYY"
// @Param   to           query string true  "период по, MM-YYYY (включительно)"
// @Param   user_id      query string false "фильтр по UUID пользователя"
// @Param   service_name query string false "фильтр по названию сервиса"
// @Success 200 {object} totalResponse
// @Failure 400 {object} errorResponse
// @Router  /subscriptions/total [get]
func (h *SubscriptionHandler) total(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	fromRaw := q.Get("from")
	toRaw := q.Get("to")
	if fromRaw == "" || toRaw == "" {
		writeError(r.Context(), w, fmt.Errorf("%w: from and to are required", domain.ErrInvalidInput))
		return
	}
	from, err := domain.ParseMonthYear(fromRaw)
	if err != nil {
		writeError(r.Context(), w, fmt.Errorf("%w: %s", domain.ErrInvalidInput, err.Error()))
		return
	}
	to, err := domain.ParseMonthYear(toRaw)
	if err != nil {
		writeError(r.Context(), w, fmt.Errorf("%w: %s", domain.ErrInvalidInput, err.Error()))
		return
	}

	filter := domain.TotalFilter{From: from, To: to}
	if v := q.Get("user_id"); v != "" {
		uid, err := uuid.Parse(v)
		if err != nil {
			writeError(r.Context(), w, fmt.Errorf("%w: invalid user_id", domain.ErrInvalidInput))
			return
		}
		filter.UserID = &uid
	}
	if v := q.Get("service_name"); v != "" {
		filter.ServiceName = &v
	}

	total, err := h.svc.Total(r.Context(), filter)
	if err != nil {
		writeError(r.Context(), w, err)
		return
	}
	writeJSON(r.Context(), w, http.StatusOK, totalResponse{Total: total})
}

func parseID(r *http.Request) (uuid.UUID, error) {
	raw := chi.URLParam(r, "id")
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%w: invalid id", domain.ErrInvalidInput)
	}
	return id, nil
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}
