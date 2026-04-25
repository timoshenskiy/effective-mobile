package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/effective-mobile/subscriptions/internal/domain"
	"github.com/google/uuid"
)

const maxPrice = 1_000_000_000

type Repository interface {
	Create(ctx context.Context, in domain.CreateSubscriptionInput) (*domain.Subscription, error)
	Get(ctx context.Context, id uuid.UUID) (*domain.Subscription, error)
	Update(ctx context.Context, id uuid.UUID, in domain.UpdateSubscriptionInput) (*domain.Subscription, error)
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, f domain.ListFilter) ([]domain.Subscription, error)
	Total(ctx context.Context, f domain.TotalFilter) (int64, error)
}

type SubscriptionService struct {
	repo   Repository
	logger *slog.Logger
}

func NewSubscriptionService(repo Repository, logger *slog.Logger) *SubscriptionService {
	return &SubscriptionService{repo: repo, logger: logger}
}

func (s *SubscriptionService) Create(ctx context.Context, in domain.CreateSubscriptionInput) (*domain.Subscription, error) {
	in.ServiceName = strings.TrimSpace(in.ServiceName)
	if err := validateCreate(in); err != nil {
		return nil, err
	}
	sub, err := s.repo.Create(ctx, in)
	if err != nil {
		s.logger.ErrorContext(ctx, "create subscription failed", "error", err)
		return nil, err
	}
	s.logger.InfoContext(ctx, "subscription created",
		"id", sub.ID, "user_id", sub.UserID, "service_name", sub.ServiceName)
	return sub, nil
}

func (s *SubscriptionService) Get(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	if id == uuid.Nil {
		return nil, fmt.Errorf("%w: id is required", domain.ErrInvalidInput)
	}
	return s.repo.Get(ctx, id)
}

func (s *SubscriptionService) Update(ctx context.Context, id uuid.UUID, in domain.UpdateSubscriptionInput) (*domain.Subscription, error) {
	if id == uuid.Nil {
		return nil, fmt.Errorf("%w: id is required", domain.ErrInvalidInput)
	}
	in.ServiceName = strings.TrimSpace(in.ServiceName)
	if err := validateUpdate(in); err != nil {
		return nil, err
	}
	sub, err := s.repo.Update(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.logger.InfoContext(ctx, "subscription updated", "id", sub.ID)
	return sub, nil
}

func (s *SubscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return fmt.Errorf("%w: id is required", domain.ErrInvalidInput)
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.logger.InfoContext(ctx, "subscription deleted", "id", id)
	return nil
}

func (s *SubscriptionService) List(ctx context.Context, f domain.ListFilter) ([]domain.Subscription, error) {
	const (
		defaultLimit = 50
		maxLimit     = 200
	)
	if f.Limit <= 0 {
		f.Limit = defaultLimit
	}
	if f.Limit > maxLimit {
		f.Limit = maxLimit
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	if f.ServiceName != nil {
		trimmed := strings.TrimSpace(*f.ServiceName)
		f.ServiceName = &trimmed
	}
	return s.repo.List(ctx, f)
}

func (s *SubscriptionService) Total(ctx context.Context, f domain.TotalFilter) (int64, error) {
	if f.From.IsZero() || f.To.IsZero() {
		return 0, fmt.Errorf("%w: from and to are required", domain.ErrInvalidInput)
	}
	if f.From.After(f.To.Time) {
		return 0, domain.ErrInvalidPeriod
	}
	if f.ServiceName != nil {
		trimmed := strings.TrimSpace(*f.ServiceName)
		f.ServiceName = &trimmed
	}
	return s.repo.Total(ctx, f)
}

func validateCreate(in domain.CreateSubscriptionInput) error {
	if in.ServiceName == "" {
		return fmt.Errorf("%w: service_name is required", domain.ErrInvalidInput)
	}
	if in.Price < 0 {
		return fmt.Errorf("%w: price must be non-negative", domain.ErrInvalidInput)
	}
	if in.Price > maxPrice {
		return fmt.Errorf("%w: price too large", domain.ErrInvalidInput)
	}
	if in.UserID == uuid.Nil {
		return fmt.Errorf("%w: user_id is required", domain.ErrInvalidInput)
	}
	if in.StartDate.IsZero() {
		return fmt.Errorf("%w: start_date is required", domain.ErrInvalidInput)
	}
	if in.EndDate != nil && !in.EndDate.IsZero() && in.EndDate.Before(in.StartDate.Time) {
		return fmt.Errorf("%w: end_date must be on or after start_date", domain.ErrInvalidInput)
	}
	return nil
}

func validateUpdate(in domain.UpdateSubscriptionInput) error {
	return validateCreate(domain.CreateSubscriptionInput(in))
}
