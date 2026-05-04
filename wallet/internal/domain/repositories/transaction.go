package repositories

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
)

type TransactionRepository struct{}

func NewTransactionRepository() *TransactionRepository {
	return &TransactionRepository{}
}

type TxRecord struct {
	TxID   string
	UserID int64
	Amount string
	State  string
	Type   string
}

// InsertIfNew inserts a transaction and returns true if it was new (not a duplicate).
func (r *TransactionRepository) InsertIfNew(ctx context.Context, tx *sqlx.Tx, rec TxRecord) (bool, error) {
	var inserted bool
	err := tx.QueryRowContext(ctx, `
		INSERT INTO transactions (tx_id, user_id, amount, state, type, status)
		VALUES ($1, $2, $3, $4, $5, 'pending')
		ON CONFLICT (tx_id) DO NOTHING
		RETURNING true
	`, rec.TxID, rec.UserID, rec.Amount, rec.State, rec.Type).Scan(&inserted)

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return inserted, err
}

func (r *TransactionRepository) UpdateStatus(ctx context.Context, tx *sqlx.Tx, txID, status string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE transactions
		SET status = $1
		WHERE tx_id = $2
	`, status, txID)
	return err
}
