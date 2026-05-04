package services

import (
	"context"
	"errors"
	"math"
	"strconv"

	"github.com/dmitri-liventsev/go-wallet-light/wallet/internal/domain/repositories"
	"github.com/jmoiron/sqlx"
)

type WalletService struct {
	db     *sqlx.DB
	users  *repositories.UserRepository
	txRepo *repositories.TransactionRepository
}

func NewWalletService(db *sqlx.DB) *WalletService {
	return &WalletService{
		db:     db,
		users:  repositories.NewUserRepository(db),
		txRepo: repositories.NewTransactionRepository(),
	}
}

type TransactionParams struct {
	UserID        int64
	TransactionID string
	State         string
	Type          string
	Amount        string
}

var (
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalidState      = errors.New("invalid state")
	ErrInvalidAmount     = errors.New("invalid amount")
)

func (s *WalletService) ProcessTransaction(ctx context.Context, p TransactionParams) error {
	amountFloat, err := strconv.ParseFloat(p.Amount, 64)
	if err != nil || amountFloat <= 0 {
		return ErrInvalidAmount
	}
	amountCents := int64(math.Round(amountFloat * 100))

	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	inserted, err := s.txRepo.InsertIfNew(ctx, tx, repositories.TxRecord{
		TxID:   p.TransactionID,
		UserID: p.UserID,
		Amount: amountCents,
		State:  p.State,
		Type:   p.Type,
	})
	if err != nil {
		return err
	}
	if !inserted {
		return nil
	}

	balance, err := s.users.GetBalanceForUpdate(ctx, tx, p.UserID)
	if err != nil {
		return err
	}

	var newBalance int64
	switch p.State {
	case "win":
		newBalance = balance + amountCents
	case "lose":
		if balance < amountCents {
			return ErrInsufficientFunds
		}
		newBalance = balance - amountCents
	default:
		return ErrInvalidState
	}

	if err := s.users.UpdateBalance(ctx, tx, p.UserID, newBalance); err != nil {
		return err
	}

	if err := s.txRepo.UpdateStatus(ctx, tx, p.TransactionID, "success"); err != nil {
		return err
	}

	return tx.Commit()
}
