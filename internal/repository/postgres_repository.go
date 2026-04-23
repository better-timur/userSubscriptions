package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"github.com/better-timur/userSubscriptions/internal/domain"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, sub domain.Subscription) (domain.Subscription, error) {
	sub.ID = uuid.NewString()

	const query = `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	var endDate any
	if !sub.EndDate.IsZero() {
		endDate = sub.EndDate
	}

	if _, err := r.db.ExecContext(
		ctx,
		query,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.UserId,
		sub.StartDate,
		endDate,
	); err != nil {
		return domain.Subscription{}, err
	}

	return sub, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (domain.Subscription, error) {
	const query = `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		WHERE id = $1
	`

	sub, err := scanSubscription(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Subscription{}, domain.ErrSubNotFound
		}
		return domain.Subscription{}, err
	}

	return sub, nil
}

func (r *PostgresRepository) List(ctx context.Context) ([]domain.Subscription, error) {
	const query = `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		ORDER BY start_date DESC, service_name ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subs := make([]domain.Subscription, 0)
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return subs, nil
}

func (r *PostgresRepository) Update(ctx context.Context, sub domain.Subscription) (domain.Subscription, error) {
	const query = `
		UPDATE subscriptions
		SET service_name = $2, price = $3, user_id = $4, start_date = $5, end_date = $6
		WHERE id = $1
	`

	var endDate any
	if !sub.EndDate.IsZero() {
		endDate = sub.EndDate
	}

	result, err := r.db.ExecContext(
		ctx,
		query,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.UserId,
		sub.StartDate,
		endDate,
	)
	if err != nil {
		return domain.Subscription{}, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return domain.Subscription{}, err
	}
	if rowsAffected == 0 {
		return domain.Subscription{}, domain.ErrSubNotFound
	}

	return sub, nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM subscriptions WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return domain.ErrSubNotFound
	}

	return nil
}

type subscriptionScanner interface {
	Scan(dest ...any) error
}

func scanSubscription(scanner subscriptionScanner) (domain.Subscription, error) {
	var sub domain.Subscription
	var endDate sql.NullTime

	if err := scanner.Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserId,
		&sub.StartDate,
		&endDate,
	); err != nil {
		return domain.Subscription{}, err
	}

	if endDate.Valid {
		sub.EndDate = endDate.Time
	}

	return sub, nil
}
