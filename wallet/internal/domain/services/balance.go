package services

import (
	"context"
	"time"
)

func (s *WalletService) GetBalance(ctx context.Context, userID int64) (float64, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	return s.users.GetBalance(ctx, userID)
}
