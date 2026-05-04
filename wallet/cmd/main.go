package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dmitri-liventsev/go-wallet-light/wallet/interfaces"
	"github.com/dmitri-liventsev/go-wallet-light/wallet/internal/domain/services"
	walletdb "github.com/dmitri-liventsev/go-wallet-light/wallet/internal/infrastructure/db"
)

func main() {
	db, err := walletdb.NewDB()
	if err != nil {
		log.Fatalf("db init failed: %v", err)
	}
	defer db.Close()

	walletSvc := services.NewWalletService(db)
	ctrl := interfaces.NewController(walletSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/user/", ctrl.Router)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Println("server started on :8080")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-stop
	log.Println("shutdown signal received")

	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()

	_ = httpServer.Shutdown(ctxShutdown)

	log.Println("server stopped")
}
