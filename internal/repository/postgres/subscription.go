package postgres

import (
	"context"
	"fmt"
	"odds-pulse/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepository struct {
	pool *pgxpool.Pool
}

func NewSubscriptionRepository(pool *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{pool: pool}
}

func (r *SubscriptionRepository) Create(ctx context.Context, sub *domain.Subscription) error {
	query := `
		INSERT INTO subscriptions (user_id, sport, min_edge_percent, min_odds, max_odds)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, is_active, created_at
   `

	err := r.pool.QueryRow(
		ctx, query,
		sub.UserID, sub.Sport, sub.MinEdgePercent, sub.MinOdds, sub.MaxOdds,
	).Scan(&sub.ID, &sub.IsActive, &sub.CreatedAt)
	if err != nil {
		return fmt.Errorf("create subscription: %w", err)
	}
	return nil
}

func (r *SubscriptionRepository) GetByUserID(ctx context.Context, userID int64) ([]domain.Subscription, error) {
	query := `
	SELECT id, user_id, sport, min_edge_percent, min_odds, max_odds, is_active, created_at
    FROM subscriptions
	WHERE user_id = $1
	ORDER BY created_at DESC
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query subscriptions: %w", err)
	}
	defer rows.Close()

	subs := make([]domain.Subscription, 0)
	for rows.Next() {
		var sub domain.Subscription
		if err := rows.Scan(
			&sub.ID,
			&sub.UserID,
			&sub.Sport,
			&sub.MinEdgePercent,
			&sub.MinOdds,
			&sub.MaxOdds,
			&sub.IsActive,
			&sub.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan subscriptions: %w", err)
		}
		subs = append(subs, sub)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate subscriptions: %w", err)
	}
	return subs, nil
}
