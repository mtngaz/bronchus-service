package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"bronchus-service/internal/domain"
)

var ErrConflict = errors.New("booking conflict")

type BookingRepository struct {
	db *sql.DB
}

func NewBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(ctx context.Context, placeID, userID int, from, to time.Time) error {
	const query = `
		INSERT INTO bookings (user_id, place_id, time_from, time_to)
		SELECT $1, $2, $3, $4
		WHERE NOT EXISTS (
			SELECT 1
			FROM bookings
			WHERE place_id = $2
			  AND $3 < time_to
			  AND time_from < $4
		)
	`

	result, err := r.db.ExecContext(ctx, query, userID, placeID, from.UTC(), to.UTC())
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrConflict
	}

	return nil
}

func (r *BookingRepository) ListByUser(ctx context.Context, userID int) ([]domain.Booking, error) {
	return r.listByField(ctx, "user_id", userID)
}

func (r *BookingRepository) ListByPlace(ctx context.Context, placeID int) ([]domain.Booking, error) {
	return r.listByField(ctx, "place_id", placeID)
}

func (r *BookingRepository) listByField(ctx context.Context, field string, value int) ([]domain.Booking, error) {
	query := fmt.Sprintf(`
		SELECT id, user_id, place_id, time_from, time_to
		FROM bookings
		WHERE %s = $1
		ORDER BY time_from ASC, id ASC
	`, field)

	rows, err := r.db.QueryContext(ctx, query, value)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bookings := make([]domain.Booking, 0)
	for rows.Next() {
		var item domain.Booking
		if err := rows.Scan(&item.ID, &item.UserID, &item.PlaceID, &item.From, &item.To); err != nil {
			return nil, err
		}
		item.From = item.From.UTC()
		item.To = item.To.UTC()
		bookings = append(bookings, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}
