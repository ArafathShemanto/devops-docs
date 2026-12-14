// Package payment takes the money for an order through a payment gateway
// (fakepay in development). The gateway, not the customer's browser, tells
// us that someone paid: by a signed server-to-server message, the IPN.
package payment

import "time"

// A payment's statuses (the CHECK in 00007_payments.sql).
const (
	Initiated   = "initiated"    // page opened, nothing heard yet
	Paid        = "paid"         // the gateway confirmed it
	Failed      = "failed"       // the customer gave up or was refused
	NeedsRefund = "needs_refund" // money came for an order that no longer waits for it
)

// Payment is one row of the payments table: one try at paying one order.
// An order may have several (a failed try, then a good one).
type Payment struct {
	ID          int64
	OrderID     int64
	TranID      string // our id for the gateway: ORD<order id>-<6 hex>
	AmountPaisa int64  // the order's total when the try started
	Status      string
	GatewayRef  *string // the gateway's val_id, once paid
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// IPN is the gateway's message: "this payment finished". Validate's
// answer has the same shape.
type IPN struct {
	TranID      string `json:"tran_id"`
	ValID       string `json:"val_id"`
	AmountPaisa int64  `json:"amount_paisa"`
	Status      string `json:"status"` // VALID or FAILED
}
