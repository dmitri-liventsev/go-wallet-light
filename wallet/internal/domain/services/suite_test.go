package services_test

import (
	"fmt"
	"os"
	"testing"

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
	testDB, err = sqlx.Open("pgx", buildTestDBURL())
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
			amount     TEXT        NOT NULL,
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

func buildTestDBURL() string {
	get := func(key, fallback string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return fallback
	}
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		get("DB_USERNAME", "postgres"),
		get("DB_PASSWORD", "password"),
		get("DB_HOST", "localhost"),
		get("DB_PORT", "5432"),
		get("DB_NAME", "txdb"),
	)
}
