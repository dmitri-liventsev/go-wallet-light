package services_test

import (
	"testing"

	"github.com/dmitri-liventsev/go-wallet-light/wallet/config"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var testDB *sqlx.DB

func TestServices(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Services Suite")
}

var _ = BeforeSuite(func() {
	var err error
	testDB, err = sqlx.Open("pgx", config.LoadDBConfig().DSN())
	Expect(err).NotTo(HaveOccurred())
	Expect(testDB.Ping()).NotTo(HaveOccurred())

	_, err = testDB.Exec(`
		CREATE TABLE IF NOT EXISTS balances (
			id      UUID   PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id BIGINT NOT NULL,
			value   BIGINT NOT NULL DEFAULT 0,
			CONSTRAINT uni_balances_user_id UNIQUE (user_id)
		)
	`)
	Expect(err).NotTo(HaveOccurred())

	_, err = testDB.Exec(`
		CREATE TABLE IF NOT EXISTS transactions (
			id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
			tx_id      TEXT        NOT NULL,
			user_id    BIGINT      NOT NULL,
			amount     BIGINT      NOT NULL,
			state      TEXT        NOT NULL,
			type       TEXT        NOT NULL,
			status     TEXT        NOT NULL DEFAULT 'pending',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			CONSTRAINT uni_transactions_tx_id UNIQUE (tx_id)
		)
	`)
	Expect(err).NotTo(HaveOccurred())
})

var _ = AfterSuite(func() {
	if testDB != nil {
		testDB.Close()
	}
})
