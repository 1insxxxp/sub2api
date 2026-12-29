package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInvoiceRecipientEmailMigrationContract(t *testing.T) {
	raw, err := FS.ReadFile("303_invoice_recipient_email_and_fee.sql")
	require.NoError(t, err)
	sql := strings.Join(strings.Fields(string(raw)), " ")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS receiver_email TEXT NOT NULL DEFAULT ''")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS fee_amount NUMERIC(20,2) NOT NULL DEFAULT 0")
}
