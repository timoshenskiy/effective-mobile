package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/effective-mobile/subscriptions/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepository struct {
	pool *pgxpool.Pool
}

func NewSubscriptionRepository(pool *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{pool: pool}
}

const subscriptionColumns = `id, service_name, price, user_id, start_date, end_date, created_at, updated_at`

func (r *SubscriptionRepository) Create(ctx context.Context, in domain.CreateSubscriptionInput) (*domain.Subscription, error) {
	const q = `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING ` + subscriptionColumns

	var endDate any
	if in.EndDate != nil {
		endDate = in.EndDate.Time
	}

	row := r.pool.QueryRow(ctx, q, in.ServiceName, in.Price, in.UserID, in.StartDate.Time, endDate)
	return scanSubscription(row)
}

func (r *SubscriptionRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	const q = `SELECT ` + subscriptionColumns + ` FROM subscriptions WHERE id = $1`
	sub, err := scanSubscription(r.pool.QueryRow(ctx, q, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return sub, nil
}

func (r *SubscriptionRepository) Update(ctx context.Context, id uuid.UUID, in domain.UpdateSubscriptionInput) (*domain.Subscription, error) {
	const q = `
		UPDATE subscriptions
		SET service_name = $1,
		    price        = $2,
		    user_id      = $3,
		    start_date   = $4,
		    end_date     = $5,
		    updated_at   = NOW()
		WHERE id = $6
		RETURNING ` + subscriptionColumns

	var endDate any
	if in.EndDate != nil {
		endDate = in.EndDate.Time
	}

	sub, err := scanSubscription(r.pool.QueryRow(ctx, q, in.ServiceName, in.Price, in.UserID, in.StartDate.Time, endDate, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return sub, nil
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const q = `DELETE FROM subscriptions WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("postgres: delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *SubscriptionRepository) List(ctx context.Context, f domain.ListFilter) ([]domain.Subscription, error) {
	var (
		conds []string
		args  []any
	)
	if f.UserID != nil {
		args = append(args, *f.UserID)
		conds = append(conds, fmt.Sprintf("user_id = $%d", len(args)))
	}
	if f.ServiceName != nil {
		args = append(args, strings.ToLower(*f.ServiceName))
		conds = append(conds, fmt.Sprintf("lower(service_name) = $%d", len(args)))
	}

	var b strings.Builder
	b.WriteString("SELECT ")
	b.WriteString(subscriptionColumns)
	b.WriteString(" FROM subscriptions")
	if len(conds) > 0 {
		b.WriteString(" WHERE ")
		b.WriteString(strings.Join(conds, " AND "))
	}
	b.WriteString(" ORDER BY created_at DESC")

	if f.Limit > 0 {
		args = append(args, f.Limit)
		b.WriteString(fmt.Sprintf(" LIMIT $%d", len(args)))
	}
	if f.Offset > 0 {
		args = append(args, f.Offset)
		b.WriteString(fmt.Sprintf(" OFFSET $%d", len(args)))
	}

	rows, err := r.pool.Query(ctx, b.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("postgres: list: %w", err)
	}
	defer rows.Close()

	out := make([]domain.Subscription, 0, 16)
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *sub)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: list iterate: %w", err)
	}
	return out, nil
}

func (r *SubscriptionRepository) Total(ctx context.Context, f domain.TotalFilter) (int64, error) {
	const q = `
		SELECT COALESCE(SUM(
			price * GREATEST(
				0,
				(
					(EXTRACT(YEAR FROM LEAST(COALESCE(end_date, $2::date), $2::date))::int * 12 +
					 EXTRACT(MONTH FROM LEAST(COALESCE(end_date, $2::date), $2::date))::int)
					-
					(EXTRACT(YEAR FROM GREATEST(start_date, $1::date))::int * 12 +
					 EXTRACT(MONTH FROM GREATEST(start_date, $1::date))::int)
					+ 1
				)
			)
		), 0)::bigint
		FROM subscriptions
		WHERE start_date <= $2::date
		  AND COALESCE(end_date, $2::date) >= $1::date
		  AND ($3::uuid IS NULL OR user_id = $3::uuid)
		  AND ($4::text IS NULL OR lower(service_name) = $4::text)
	`

	var (
		userID      any
		serviceName any
	)
	if f.UserID != nil {
		userID = *f.UserID
	}
	if f.ServiceName != nil {
		serviceName = strings.ToLower(*f.ServiceName)
	}

	var total int64
	if err := r.pool.QueryRow(ctx, q, f.From.Time, f.To.Time, userID, serviceName).Scan(&total); err != nil {
		return 0, fmt.Errorf("postgres: total: %w", err)
	}
	return total, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanSubscription(r rowScanner) (*domain.Subscription, error) {
	var sub domain.Subscription
	endDate := &domain.MonthYear{}

	err := r.Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		endDate,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if !endDate.IsZero() {
		sub.EndDate = endDate
	}
	return &sub, nil
}
