package order

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"shopapi/internal/audit"
	"shopapi/internal/rbac"
)

// System is the "permission" of a move only the shop's own code makes:
// an order becomes paid when the payment gateway says so (Lesson 20),
// never because a person asked. No role has it, so a request gets 403.
const System = "system"

type move struct {
	from, to string
}

// rules is every move an order may make, and the permission it needs. A
// move that is not here is not allowed at all, whoever asks:
//
//	pending_payment -> paid -> processing -> shipped -> delivered
//	pending_payment -> cancelled (stock goes back)
//	paid, processing, shipped, delivered -> refunded
var rules = map[move]string{
	{PendingPayment, Paid}:      System,
	{PendingPayment, Cancelled}: rbac.OrderStatus, // the customer too: POST /orders/{id}/cancel
	{Paid, Processing}:          rbac.OrderStatus,
	{Processing, Shipped}:       rbac.OrderStatus,
	{Shipped, Delivered}:        rbac.OrderStatus,
	{Paid, Refunded}:            rbac.OrderRefund,
	{Processing, Refunded}:      rbac.OrderRefund,
	{Shipped, Refunded}:         rbac.OrderRefund,
	{Delivered, Refunded}:       rbac.OrderRefund,
}

// Rule says whether an order may go from one status to another, and
// which permission that needs.
func Rule(from, to string) (perm string, ok bool) {
	perm, ok = rules[move{from, to}]
	return perm, ok
}

// MoveError: a move the rules don't have.
type MoveError struct {
	From, To string
}

func (e MoveError) Error() string {
	return fmt.Sprintf("cannot move order from %s to %s", e.From, e.To)
}

var ErrChanged = errors.New("order changed, reload it")

// Move changes an order's status inside tx, the caller's transaction, and
// records it in the audit log. WHERE status = from: if someone moved the
// order after we read it, 0 rows change (ErrChanged), so two people can't
// ship and cancel the same order at the same moment.
func Move(tx *gorm.DB, actorID, id int64, from, to string) error {
	set := map[string]any{"status": to}
	if to == Paid {
		set["paid_at"] = gorm.Expr("now()")
	}
	res := tx.Model(&Order{}).Where("id = ? AND status = ?", id, from).Updates(set)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrChanged
	}
	if to == Cancelled {
		// The order never left the shop: its items go back on the shelf.
		err := tx.Exec(`UPDATE products p SET stock = p.stock + oi.quantity, updated_at = now()
FROM order_items oi WHERE oi.order_id = ? AND p.id = oi.product_id`, id).Error
		if err != nil {
			return err
		}
	}
	return audit.Log(tx, audit.Entry{
		ActorID: actorID, Action: "order.status_changed", TargetType: "order", TargetID: id,
		Details: map[string]any{"from": from, "to": to},
	})
}

// ChangeStatus moves an order in its own transaction and returns it as it
// is now. The caller has checked Rule and the permission.
func (s *Service) ChangeStatus(ctx context.Context, actorID, id int64, from, to string) (Order, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return Move(tx, actorID, id, from, to)
	})
	if err != nil {
		return Order{}, err
	}
	return s.Get(ctx, Viewer{All: true}, id)
}
