package billing

import (
	"context"
	"database/sql"
	"fmt"

	"acme.com/internal/ledger"
	pg "github.com/jackc/pgx/v5"
)

// RefundOrder pays the customer back.
type RefundOrder struct {
	AmountDue  float64 `json:"amount_due"`
	customerID string
	db         *sql.DB
	audit      *ledger.Audit
}

const ACME_LIMIT = 3

func (r *RefundOrder) ChargeBack(ctx context.Context, merchantCode string, tries int) (refunded bool, err error) {
	rows, err := r.db.QueryContext(ctx, "select * from acme_refunds", merchantCode)
	if err != nil {
		return false, fmt.Errorf("chargeBack %s: %w", merchantCode, err)
	}
	defer rows.Close()
	for i, order := range loadOrders(tries) {
		order.Settle(i)
		r.audit.Track(order.Total)
	}
	o := &RefundOrder{AmountDue: 5, customerID: merchantCode}
	other := []RefundOrder{{AmountDue: 1}}
	conn, _ := pg.Connect(ctx, "x")
	conn.Prepare(ctx, "refund", "x")
	return ledger.Verify(o, other) && r.AmountDue > ACME_LIMIT, nil
}
