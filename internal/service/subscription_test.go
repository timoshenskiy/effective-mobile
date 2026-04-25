package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/effective-mobile/subscriptions/internal/domain"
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

func newSvc(repo Repository) *SubscriptionService {
	return NewSubscriptionService(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestCreate_Validation(t *testing.T) {
	svc := newSvc(&fakeRepo{})

	uid := uuid.New()
	good := domain.CreateSubscriptionInput{
		ServiceName: "Yandex Plus",
		Price:       400,
		UserID:      uid,
		StartDate:   domain.NewMonthYear(2025, 7),
	}
	end := domain.NewMonthYear(2025, 6)
	cases := []struct {
		name string
		in   domain.CreateSubscriptionInput
	}{
		{"missing name", func() domain.CreateSubscriptionInput { c := good; c.ServiceName = ""; return c }()},
		{"negative price", func() domain.CreateSubscriptionInput { c := good; c.Price = -1; return c }()},
		{"missing user", func() domain.CreateSubscriptionInput { c := good; c.UserID = uuid.Nil; return c }()},
		{"missing start", func() domain.CreateSubscriptionInput {
			c := good
			c.StartDate = domain.MonthYear{}
			return c
		}()},
		{"end before start", func() domain.CreateSubscriptionInput { c := good; c.EndDate = &end; return c }()},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), tt.in)
			require.Error(t, err)
			assert.ErrorIs(t, err, domain.ErrInvalidInput)
		})
	}
}

func TestCreate_DelegatesToRepo(t *testing.T) {
	uid := uuid.New()
	want := &domain.Subscription{ID: uuid.New(), ServiceName: "Yandex Plus", Price: 400, UserID: uid}
	repo := &fakeRepo{
		createFn: func(_ context.Context, in domain.CreateSubscriptionInput) (*domain.Subscription, error) {
			assert.Equal(t, "Yandex Plus", in.ServiceName)
			return want, nil
		},
	}
	svc := newSvc(repo)

	got, err := svc.Create(context.Background(), domain.CreateSubscriptionInput{
		ServiceName: "Yandex Plus",
		Price:       400,
		UserID:      uid,
		StartDate:   domain.NewMonthYear(2025, 7),
	})
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestGet_RejectsNilID(t *testing.T) {
	svc := newSvc(&fakeRepo{})
	_, err := svc.Get(context.Background(), uuid.Nil)
	assert.ErrorIs(t, err, domain.ErrInvalidInput)
}

func TestDelete_PropagatesNotFound(t *testing.T) {
	repo := &fakeRepo{deleteFn: func(context.Context, uuid.UUID) error { return domain.ErrNotFound }}
	svc := newSvc(repo)
	err := svc.Delete(context.Background(), uuid.New())
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestList_NormalisesPagination(t *testing.T) {
	var captured domain.ListFilter
	repo := &fakeRepo{listFn: func(_ context.Context, f domain.ListFilter) ([]domain.Subscription, error) {
		captured = f
		return []domain.Subscription{}, nil
	}}
	svc := newSvc(repo)

	_, err := svc.List(context.Background(), domain.ListFilter{Limit: 0, Offset: -5})
	require.NoError(t, err)
	assert.Equal(t, 50, captured.Limit)
	assert.Equal(t, 0, captured.Offset)

	_, err = svc.List(context.Background(), domain.ListFilter{Limit: 1000})
	require.NoError(t, err)
	assert.Equal(t, 200, captured.Limit)
}

func TestTotal_Validation(t *testing.T) {
	svc := newSvc(&fakeRepo{})

	_, err := svc.Total(context.Background(), domain.TotalFilter{})
	assert.ErrorIs(t, err, domain.ErrInvalidInput)

	_, err = svc.Total(context.Background(), domain.TotalFilter{
		From: domain.NewMonthYear(2025, 12),
		To:   domain.NewMonthYear(2025, 1),
	})
	assert.ErrorIs(t, err, domain.ErrInvalidPeriod)
}

func TestTotal_DelegatesToRepo(t *testing.T) {
	repo := &fakeRepo{totalFn: func(context.Context, domain.TotalFilter) (int64, error) {
		return 1234, nil
	}}
	svc := newSvc(repo)
	got, err := svc.Total(context.Background(), domain.TotalFilter{
		From: domain.NewMonthYear(2025, 1),
		To:   domain.NewMonthYear(2025, 12),
	})
	require.NoError(t, err)
	assert.Equal(t, int64(1234), got)
}

func TestTotal_PropagatesRepoError(t *testing.T) {
	wantErr := errors.New("boom")
	repo := &fakeRepo{totalFn: func(context.Context, domain.TotalFilter) (int64, error) {
		return 0, wantErr
	}}
	svc := newSvc(repo)
	_, err := svc.Total(context.Background(), domain.TotalFilter{
		From: domain.NewMonthYear(2025, 1),
		To:   domain.NewMonthYear(2025, 12),
	})
	assert.ErrorIs(t, err, wantErr)
}
