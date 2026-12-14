package payment

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"

	"gorm.io/gorm"

	"shopapi/internal/order"
)

var (
	ErrOrderNotFound = errors.New("order not found")
	ErrNotPending    = errors.New("order is not waiting for payment")
	ErrUnknownTran   = errors.New("payment not found")
	ErrNotConfirmed  = errors.New("payment not confirmed by the gateway")
	ErrAmount        = errors.New("amount does not match")
)

type Service struct {
	db        *gorm.DB
	gw        Gateway
	publicURL string // PUBLIC_API_URL: where the gateway reaches this API
	siteURL   string // APP_BASE_URL: the website the customer goes back to
}

func NewService(db *gorm.DB, gw Gateway, publicURL, siteURL string) *Service {
	return &Service{db: db, gw: gw, publicURL: publicURL, siteURL: siteURL}
}

// Start opens a payment for one of the customer's own orders and returns
// the gateway's page, where the customer pays.
func (s *Service) Start(ctx context.Context, userID, orderID int64) (Payment, string, error) {
	var o order.Order
	err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", orderID, userID).First(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Payment{}, "", ErrOrderNotFound
	}
	if err != nil {
		return Payment{}, "", err
	}
	if o.Status != order.PendingPayment {
		return Payment{}, "", ErrNotPending
	}

	b := make([]byte, 3)
	rand.Read(b)
	p := Payment{OrderID: o.ID, TranID: fmt.Sprintf("ORD%d-%s", o.ID, hex.EncodeToString(b)),
		AmountPaisa: o.TotalPaisa, Status: Initiated}
	if err := s.db.WithContext(ctx).Create(&p).Error; err != nil {
		return Payment{}, "", err
	}
	pageURL, err := s.gw.StartSession(ctx, sessionRequest{
		TranID: p.TranID, AmountPaisa: p.AmountPaisa,
		IPNURL:     s.publicURL + "/api/v1/payments/ipn",
		SuccessURL: fmt.Sprintf("%s/orders/%d?payment=success", s.siteURL, o.ID),
		FailURL:    fmt.Sprintf("%s/orders/%d?payment=fail", s.siteURL, o.ID),
	})
	return p, pageURL, err
}

// CheckSignature: did the gateway (someone with our shared secret) send
// exactly this body?
func (s *Service) CheckSignature(body []byte, signature string) bool {
	return s.gw.Verify(body, signature)
}

// HandleIPN acts on a signed IPN and says what happened: paid, failed,
// needs refund, or already processed. The same IPN may come many times
// (gateways send again when unsure); only the first one changes anything.
func (s *Service) HandleIPN(ctx context.Context, n IPN) (string, error) {
	var p Payment
	err := s.db.WithContext(ctx).Where("tran_id = ?", n.TranID).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", ErrUnknownTran
	}
	if err != nil {
		return "", err
	}
	if p.Status != Initiated {
		return "already processed", nil
	}

	if n.Status != "VALID" {
		// Refused or given up. The order stays pending_payment, so the
		// customer can try again with a new payment.
		err := s.db.WithContext(ctx).Model(&p).Where("status = ?", Initiated).Update("status", Failed).Error
		return "failed", err
	}

	if err := s.confirm(ctx, p, n); err != nil {
		return "", err
	}

	result := "paid"
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// WHERE status = 'initiated': if two copies of the IPN arrive at
		// the same moment, only one changes the row; the other sees 0 rows.
		res := tx.Model(&Payment{}).Where("id = ? AND status = ?", p.ID, Initiated).
			Updates(map[string]any{"status": Paid, "gateway_ref": n.ValID})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			result = "already processed"
			return nil
		}
		err := order.Move(tx, 0, p.OrderID, order.PendingPayment, order.Paid) // actor 0 = the system
		if errors.Is(err, order.ErrChanged) {
			// The money came, but the order stopped waiting for it (the
			// customer cancelled meanwhile). Keep the record and tell a person.
			slog.Warn("money came for an order that is not waiting: refund it",
				"order_id", p.OrderID, "tran_id", p.TranID, "amount_paisa", p.AmountPaisa)
			result = "needs refund"
			return tx.Model(&Payment{}).Where("id = ?", p.ID).Update("status", NeedsRefund).Error
		}
		return err
	})
	return result, err
}

// confirm asks the gateway itself whether this payment really happened,
// and for how much. The signature says the message came from the gateway;
// this says the money did.
func (s *Service) confirm(ctx context.Context, p Payment, n IPN) error {
	v, err := s.gw.Validate(ctx, n.ValID)
	if err != nil {
		return err
	}
	if v.Status != "VALID" || v.TranID != p.TranID {
		return ErrNotConfirmed
	}
	if v.AmountPaisa != p.AmountPaisa || n.AmountPaisa != p.AmountPaisa {
		slog.Warn("payment amount does not match", "tran_id", p.TranID,
			"want_paisa", p.AmountPaisa, "got_paisa", v.AmountPaisa)
		return ErrAmount
	}
	return nil
}
