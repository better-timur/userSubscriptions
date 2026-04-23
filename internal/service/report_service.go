package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/better-timur/userSubscriptions/internal/domain"
	"time"
)

type ReportService struct {
	db *sql.DB
}

func NewReportService(db *sql.DB) *ReportService {
	return &ReportService{db}
}

type RevenueFilter struct {
	From    time.Time
	To      time.Time
	UserID  *string
	SubName *string
}

func (s *ReportService) GetRevenue(ctx context.Context, f RevenueFilter) (uint, error) {
	// можно было посчитать одним запросом и вернуть лишь скаляр-ответ, но слишком уж он громоздкий получится
	query := `
		SELECT
		    price,
		    GREATEST(start_date, $1) as start,
		    LEAST(COALESCE(end_date, $2), $2) as end
		FROM subscriptions
		WHERE start_date <= $2
		  AND COALESCE(end_date, $2) >= $1
	`
	args := []any{f.From, f.To}
	argPos := 3

	if f.UserID != nil && *f.UserID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", argPos)
		args = append(args, *f.UserID)
		argPos++
	}

	if f.SubName != nil && *f.SubName != "" {
		query += fmt.Sprintf(" AND service_name ILIKE $%d", argPos)
		args = append(args, *f.SubName)
		argPos++
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	var rev uint
	sub := domain.Subscription{}

	for rows.Next() {
		if err := rows.Scan(&sub.Price, &sub.StartDate, &sub.EndDate); err != nil {
			return 0, err
		}
		rev += sub.Price * getMonthsCount(sub.StartDate, sub.EndDate)
	}

	if err := rows.Err(); err != nil {
		return 0, err
	}

	return rev, nil
}

func getMonthsCount(from, to time.Time) uint {
	ym := (to.Year() - from.Year()) * 12
	mm := int(to.Month()) - int(from.Month()) + 1

	return uint(ym + mm)
}
