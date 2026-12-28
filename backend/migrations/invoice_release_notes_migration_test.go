package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInvoiceAndReleaseNotesMigrationContract(t *testing.T) {
	raw, err := FS.ReadFile("302_invoice_and_release_notes.sql")
	require.NoError(t, err)
	sql := strings.Join(strings.Fields(string(raw)), " ")

	for _, fragment := range []string{
		"CREATE TABLE IF NOT EXISTS invoice_applications",
		"CHECK (invoice_type = 'ordinary')",
		"CREATE TABLE IF NOT EXISTS invoice_application_orders",
		"PRIMARY KEY (invoice_application_id, payment_order_id)",
		"ADD COLUMN IF NOT EXISTS active_invoice_application_id BIGINT NULL",
		"CREATE TRIGGER payment_order_active_invoice_refund_guard",
		"NEW.active_invoice_application_id IS NOT NULL",
		"CREATE TABLE IF NOT EXISTS invoice_balance_deductions",
		"CREATE TABLE IF NOT EXISTS release_notes",
		"status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published'))",
		"UNIQUE (version, build_commit)",
	} {
		require.Contains(t, sql, fragment)
	}
}
