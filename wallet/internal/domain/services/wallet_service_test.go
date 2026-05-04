package services_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/dmitri-liventsev/go-wallet-light/wallet/internal/domain/services"
)

var _ = Describe("WalletService", func() {
	var (
		svc *services.WalletService
		ctx = context.Background()
	)

	BeforeEach(func() {
		_, err := testDB.Exec(`TRUNCATE balances, transactions`)
		Expect(err).NotTo(HaveOccurred())

		// user 1: 10.00 (1000 cents)
		_, err = testDB.Exec(`INSERT INTO balances (user_id, value) VALUES (1, 1000)`)
		Expect(err).NotTo(HaveOccurred())

		svc = services.NewWalletService(testDB)
	})

	Describe("ProcessTransaction", func() {

		Context("win", func() {
			It("increases the balance", func() {
				err := svc.ProcessTransaction(ctx, services.TransactionParams{
					UserID: 1, TransactionID: "tx-win-1",
					State: "win", Type: "game", Amount: "5.00",
				})
				Expect(err).NotTo(HaveOccurred())

				balance, err := svc.GetBalance(ctx, 1)
				Expect(err).NotTo(HaveOccurred())
				Expect(balance).To(Equal(15.00))
			})
		})

		Context("lose", func() {
			It("decreases the balance", func() {
				err := svc.ProcessTransaction(ctx, services.TransactionParams{
					UserID: 1, TransactionID: "tx-lose-1",
					State: "lose", Type: "game", Amount: "4.00",
				})
				Expect(err).NotTo(HaveOccurred())

				balance, err := svc.GetBalance(ctx, 1)
				Expect(err).NotTo(HaveOccurred())
				Expect(balance).To(Equal(6.00))
			})

			It("does not allow balance to go negative", func() {
				err := svc.ProcessTransaction(ctx, services.TransactionParams{
					UserID: 1, TransactionID: "tx-lose-overdraft",
					State: "lose", Type: "game", Amount: "20.00",
				})
				Expect(err).To(MatchError(services.ErrInsufficientFunds))

				balance, err := svc.GetBalance(ctx, 1)
				Expect(err).NotTo(HaveOccurred())
				Expect(balance).To(Equal(10.00)) // unchanged
			})

			It("allows balance to reach exactly zero", func() {
				err := svc.ProcessTransaction(ctx, services.TransactionParams{
					UserID: 1, TransactionID: "tx-lose-zero",
					State: "lose", Type: "game", Amount: "10.00",
				})
				Expect(err).NotTo(HaveOccurred())

				balance, err := svc.GetBalance(ctx, 1)
				Expect(err).NotTo(HaveOccurred())
				Expect(balance).To(Equal(0.00))
			})
		})

		Context("idempotency", func() {
			It("applies the same transaction only once", func() {
				params := services.TransactionParams{
					UserID: 1, TransactionID: "tx-idempotent",
					State: "win", Type: "game", Amount: "5.00",
				}

				Expect(svc.ProcessTransaction(ctx, params)).To(Succeed())
				Expect(svc.ProcessTransaction(ctx, params)).To(Succeed())

				balance, err := svc.GetBalance(ctx, 1)
				Expect(err).NotTo(HaveOccurred())
				Expect(balance).To(Equal(15.00)) // added only once
			})

			It("does not apply a duplicate lose transaction twice", func() {
				params := services.TransactionParams{
					UserID: 1, TransactionID: "tx-lose-idempotent",
					State: "lose", Type: "game", Amount: "3.00",
				}

				Expect(svc.ProcessTransaction(ctx, params)).To(Succeed())
				Expect(svc.ProcessTransaction(ctx, params)).To(Succeed())

				balance, err := svc.GetBalance(ctx, 1)
				Expect(err).NotTo(HaveOccurred())
				Expect(balance).To(Equal(7.00)) // deducted only once
			})
		})

		Context("invalid input", func() {
			It("rejects unknown state", func() {
				err := svc.ProcessTransaction(ctx, services.TransactionParams{
					UserID: 1, TransactionID: "tx-bad-state",
					State: "refund", Type: "game", Amount: "1.00",
				})
				Expect(err).To(MatchError(services.ErrInvalidState))
			})

			It("rejects non-positive amount", func() {
				err := svc.ProcessTransaction(ctx, services.TransactionParams{
					UserID: 1, TransactionID: "tx-bad-amount",
					State: "win", Type: "game", Amount: "0.00",
				})
				Expect(err).To(MatchError(services.ErrInvalidAmount))
			})
		})
	})

	Describe("GetBalance", func() {
		It("returns the correct balance", func() {
			balance, err := svc.GetBalance(ctx, 1)
			Expect(err).NotTo(HaveOccurred())
			Expect(balance).To(Equal(10.00))
		})

		It("returns error for unknown user", func() {
			_, err := svc.GetBalance(ctx, 999)
			Expect(err).To(HaveOccurred())
		})
	})
})
