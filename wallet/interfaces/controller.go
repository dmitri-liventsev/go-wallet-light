package interfaces

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/dmitri-liventsev/go-wallet-light/wallet/internal/domain/services"
)

var validSourceTypes = map[string]bool{
	"game":    true,
	"server":  true,
	"payment": true,
}

type Controller struct {
	wallet *services.WalletService
}

func NewController(wallet *services.WalletService) *Controller {
	return &Controller{wallet: wallet}
}

func (c *Controller) Router(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	if strings.Contains(path, "/transaction") {
		c.handleTransaction(w, r)
		return
	}

	if strings.Contains(path, "/balance") {
		c.handleBalance(w, r)
		return
	}

	http.NotFound(w, r)
}

type transactionRequest struct {
	State         string `json:"state"`
	Amount        string `json:"amount"`
	TransactionID string `json:"transactionId"`
}

func (c *Controller) handleTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := parseUserID(r.URL.Path)
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}

	sourceType := r.Header.Get("Source-Type")
	if !validSourceTypes[sourceType] {
		http.Error(w, "invalid Source-Type", http.StatusBadRequest)
		return
	}

	var req transactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	log.Printf("TX user=%d id=%s state=%s amount=%s source=%s",
		userID, req.TransactionID, req.State, req.Amount, sourceType,
	)

	err = c.wallet.ProcessTransaction(r.Context(), services.TransactionParams{
		UserID:        userID,
		TransactionID: req.TransactionID,
		State:         req.State,
		Type:          sourceType,
		Amount:        req.Amount,
	})

	if err != nil {
		if errors.Is(err, services.ErrInsufficientFunds) ||
			errors.Is(err, services.ErrInvalidState) ||
			errors.Is(err, services.ErrInvalidAmount) {
			log.Printf("ERROR TX user=%d id=%s state=%s amount=%s: %v",
				userID, req.TransactionID, req.State, req.Amount, err)
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		log.Printf("ERROR TX user=%d id=%s state=%s amount=%s: %v",
			userID, req.TransactionID, req.State, req.Amount, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

type balanceResponse struct {
	UserID  uint64 `json:"userId"`
	Balance string `json:"balance"`
}

func (c *Controller) handleBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := parseUserID(r.URL.Path)
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}

	balance, err := c.wallet.GetBalance(r.Context(), userID)
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	resp := balanceResponse{
		UserID:  uint64(userID),
		Balance: fmt.Sprintf("%.2f", balance),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func parseUserID(path string) (int64, error) {
	parts := strings.Split(path, "/")
	if len(parts) < 3 {
		return 0, fmt.Errorf("bad path")
	}
	id, err := strconv.ParseUint(parts[2], 10, 64)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("invalid user id")
	}
	return int64(id), nil
}
