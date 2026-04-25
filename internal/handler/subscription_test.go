package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/effective-mobile/subscriptions/internal/domain"
	"github.com/effective-mobile/subscriptions/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeRepo struct {
	createFn func(context.Context, domain.CreateSubscriptionInput) (*domain.Subscription, error)
	getFn    func(context.Context, uuid.UUID) (*domain.Subscription, error)
	updateFn func(context.Context, uuid.UUID, domain.UpdateSubscriptionInput) (*domain.Subscription, error)
	deleteFn func(context.Context, uuid.UUID) error
	listFn   func(context.Context, domain.ListFilter) ([]domain.Subscription, error)
	totalFn  func(context.Context, domain.TotalFilter) (int64, error)
}

func (f *fakeRepo) Create(ctx context.Context, in domain.CreateSubscriptionInput) (*domain.Subscription, error) {
	return f.createFn(ctx, in)
}
func (f *fakeRepo) Get(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	return f.getFn(ctx, id)
}
func (f *fakeRepo) Update(ctx context.Context, id uuid.UUID, in domain.UpdateSubscriptionInput) (*domain.Subscription, error) {
	return f.updateFn(ctx, id, in)
}
func (f *fakeRepo) Delete(ctx context.Context, id uuid.UUID) error { return f.deleteFn(ctx, id) }
func (f *fakeRepo) List(ctx context.Context, fl domain.ListFilter) ([]domain.Subscription, error) {
	return f.listFn(ctx, fl)
}
func (f *fakeRepo) Total(ctx context.Context, fl domain.TotalFilter) (int64, error) {
	return f.totalFn(ctx, fl)
}

func newRouter(repo service.Repository) http.Handler {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := service.NewSubscriptionService(repo, log)
	h := NewSubscriptionHandler(svc)
	r := chi.NewRouter()
	h.Register(r)
	return r
}

func TestCreate_Success(t *testing.T) {
	uid := uuid.MustParse("60601fee-2bf1-4721-ae6f-7636e79a0cba")
	subID := uuid.New()
	repo := &fakeRepo{
		createFn: func(_ context.Context, in domain.CreateSubscriptionInput) (*domain.Subscription, error) {
			assert.Equal(t, "Yandex Plus", in.ServiceName)
			assert.Equal(t, 400, in.Price)
			assert.Equal(t, uid, in.UserID)
			assert.Equal(t, "07-2025", in.StartDate.String())
			assert.Nil(t, in.EndDate)
			return &domain.Subscription{
				ID:          subID,
				ServiceName: in.ServiceName,
				Price:       in.Price,
				UserID:      in.UserID,
				StartDate:   in.StartDate,
			}, nil
		},
	}
	r := newRouter(repo)

	body := `{"service_name":"Yandex Plus","price":400,"user_id":"60601fee-2bf1-4721-ae6f-7636e79a0cba","start_date":"07-2025"}`
	req := httptest.NewRequest(http.MethodPost, "/subscriptions/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	require.Equal(t, http.StatusCreated, rr.Code, rr.Body.String())
	var got domain.Subscription
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &got))
	assert.Equal(t, subID, got.ID)
	assert.Equal(t, "Yandex Plus", got.ServiceName)
}

func TestCreate_InvalidJSON(t *testing.T) {
	r := newRouter(&fakeRepo{})
	req := httptest.NewRequest(http.MethodPost, "/subscriptions/", strings.NewReader(`{nope`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestCreate_RejectsUnknownFields(t *testing.T) {
	r := newRouter(&fakeRepo{})
	body := `{"service_name":"Yandex Plus","price":400,"user_id":"60601fee-2bf1-4721-ae6f-7636e79a0cba","start_date":"07-2025","unexpected":"x"}`
	req := httptest.NewRequest(http.MethodPost, "/subscriptions/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestCreate_BodyTooLarge(t *testing.T) {
	r := newRouter(&fakeRepo{})
	huge := bytes.Repeat([]byte("a"), maxBodyBytes+128)
	req := httptest.NewRequest(http.MethodPost, "/subscriptions/", bytes.NewReader(huge))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestGet_NotFound(t *testing.T) {
	repo := &fakeRepo{getFn: func(context.Context, uuid.UUID) (*domain.Subscription, error) {
		return nil, domain.ErrNotFound
	}}
	r := newRouter(repo)
	req := httptest.NewRequest(http.MethodGet, "/subscriptions/"+uuid.New().String(), nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusNotFound, rr.Code)
}

func TestGet_InvalidID(t *testing.T) {
	r := newRouter(&fakeRepo{})
	req := httptest.NewRequest(http.MethodGet, "/subscriptions/not-a-uuid", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestUpdate_Success(t *testing.T) {
	id := uuid.New()
	uid := uuid.MustParse("60601fee-2bf1-4721-ae6f-7636e79a0cba")
	repo := &fakeRepo{
		updateFn: func(_ context.Context, gotID uuid.UUID, in domain.UpdateSubscriptionInput) (*domain.Subscription, error) {
			assert.Equal(t, id, gotID)
			assert.Equal(t, uid, in.UserID)
			assert.Equal(t, 500, in.Price)
			return &domain.Subscription{ID: gotID, ServiceName: in.ServiceName, Price: in.Price, UserID: in.UserID, StartDate: in.StartDate}, nil
		},
	}
	r := newRouter(repo)
	body := `{"service_name":"Yandex Plus","price":500,"user_id":"60601fee-2bf1-4721-ae6f-7636e79a0cba","start_date":"08-2025"}`
	req := httptest.NewRequest(http.MethodPut, "/subscriptions/"+id.String(), strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
}

func TestDelete_NoContent(t *testing.T) {
	repo := &fakeRepo{deleteFn: func(context.Context, uuid.UUID) error { return nil }}
	r := newRouter(repo)
	req := httptest.NewRequest(http.MethodDelete, "/subscriptions/"+uuid.New().String(), nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusNoContent, rr.Code)
}

func TestList_AppliesFilters(t *testing.T) {
	var captured domain.ListFilter
	repo := &fakeRepo{listFn: func(_ context.Context, f domain.ListFilter) ([]domain.Subscription, error) {
		captured = f
		return []domain.Subscription{}, nil
	}}
	r := newRouter(repo)
	uid := uuid.New()
	url := "/subscriptions/?user_id=" + uid.String() + "&service_name=Yandex+Plus&limit=10&offset=5"
	req := httptest.NewRequest(http.MethodGet, url, nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	require.Equal(t, http.StatusOK, rr.Code)
	require.NotNil(t, captured.UserID)
	assert.Equal(t, uid, *captured.UserID)
	require.NotNil(t, captured.ServiceName)
	assert.Equal(t, "Yandex Plus", *captured.ServiceName)
	assert.Equal(t, 10, captured.Limit)
	assert.Equal(t, 5, captured.Offset)
}

func TestList_BadUserID(t *testing.T) {
	r := newRouter(&fakeRepo{})
	req := httptest.NewRequest(http.MethodGet, "/subscriptions/?user_id=not-uuid", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestTotal_Success(t *testing.T) {
	var captured domain.TotalFilter
	repo := &fakeRepo{totalFn: func(_ context.Context, f domain.TotalFilter) (int64, error) {
		captured = f
		return 1200, nil
	}}
	r := newRouter(repo)
	uid := uuid.New()
	url := "/subscriptions/total?from=01-2025&to=12-2025&user_id=" + uid.String() + "&service_name=Yandex+Plus"
	req := httptest.NewRequest(http.MethodGet, url, nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	var resp totalResponse
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	assert.Equal(t, int64(1200), resp.Total)

	assert.Equal(t, "01-2025", captured.From.String())
	assert.Equal(t, "12-2025", captured.To.String())
	require.NotNil(t, captured.UserID)
	assert.Equal(t, uid, *captured.UserID)
	require.NotNil(t, captured.ServiceName)
	assert.Equal(t, "Yandex Plus", *captured.ServiceName)
}

func TestTotal_MissingDates(t *testing.T) {
	r := newRouter(&fakeRepo{})
	req := httptest.NewRequest(http.MethodGet, "/subscriptions/total", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestTotal_InvalidPeriod(t *testing.T) {
	r := newRouter(&fakeRepo{})
	req := httptest.NewRequest(http.MethodGet, "/subscriptions/total?from=12-2025&to=01-2025", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestTotal_RepoError(t *testing.T) {
	repo := &fakeRepo{totalFn: func(context.Context, domain.TotalFilter) (int64, error) {
		return 0, errors.New("postgres: some driver detail")
	}}
	r := newRouter(repo)
	req := httptest.NewRequest(http.MethodGet, "/subscriptions/total?from=01-2025&to=12-2025", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusInternalServerError, rr.Code)

	body := rr.Body.String()
	assert.NotContains(t, body, "postgres:")
	var resp errorResponse
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	assert.Equal(t, "internal server error", resp.Error)
}

func TestRecover_Panic(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	r := chi.NewRouter()
	r.Use(Recover(log))
	r.Get("/boom", func(http.ResponseWriter, *http.Request) {
		panic("oops")
	})
	req := httptest.NewRequest(http.MethodGet, "/boom", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.NotContains(t, rr.Body.String(), "oops")
}

func TestCreate_TrimsServiceName(t *testing.T) {
	repo := &fakeRepo{
		createFn: func(_ context.Context, in domain.CreateSubscriptionInput) (*domain.Subscription, error) {
			assert.Equal(t, "Yandex Plus", in.ServiceName)
			return &domain.Subscription{ID: uuid.New(), ServiceName: in.ServiceName}, nil
		},
	}
	r := newRouter(repo)
	body := `{"service_name":"   Yandex Plus   ","price":400,"user_id":"60601fee-2bf1-4721-ae6f-7636e79a0cba","start_date":"07-2025"}`
	req := httptest.NewRequest(http.MethodPost, "/subscriptions/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusCreated, rr.Code)
}

func TestCreate_BlankServiceName(t *testing.T) {
	r := newRouter(&fakeRepo{})
	body := `{"service_name":"   ","price":400,"user_id":"60601fee-2bf1-4721-ae6f-7636e79a0cba","start_date":"07-2025"}`
	req := httptest.NewRequest(http.MethodPost, "/subscriptions/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestList_ServiceNameWildcard(t *testing.T) {
	var captured domain.ListFilter
	repo := &fakeRepo{listFn: func(_ context.Context, f domain.ListFilter) ([]domain.Subscription, error) {
		captured = f
		return nil, nil
	}}
	r := newRouter(repo)
	req := httptest.NewRequest(http.MethodGet, "/subscriptions/?service_name=%25", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	require.Equal(t, http.StatusOK, rr.Code)
	require.NotNil(t, captured.ServiceName)
	assert.Equal(t, "%", *captured.ServiceName)
}

var _ service.Repository = (*fakeRepo)(nil)
