package repositories

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

// GetBalance returns the user balance in dollars (cents / 100).
func (r *UserRepository) GetBalance(ctx context.Context, userID int64) (float64, error) {
	var cents int64
	err := r.db.GetContext(ctx, &cents, `
		SELECT value
		FROM balances
		WHERE user_id = $1
	`, userID)
	return float64(cents) / 100, err
}

// GetBalanceForUpdate locks the user row and returns balance in cents.
func (r *UserRepository) GetBalanceForUpdate(ctx context.Context, tx *sqlx.Tx, userID int64) (int64, error) {
	var cents int64
	err := tx.GetContext(ctx, &cents, `
		SELECT value
		FROM balances
		WHERE user_id = $1
		FOR UPDATE
	`, userID)
	return cents, err
}

// UpdateBalance sets the user balance in cents.
func (r *UserRepository) UpdateBalance(ctx context.Context, tx *sqlx.Tx, userID, cents int64) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE balances
		SET value = $1
		WHERE user_id = $2
	`, cents, userID)
	return err
}
