package order

import (
	"strings"
	"time"

	"shopapi/internal/httpx"
)

type checkoutRequest struct {
	AddressID  int64  `json:"address_id" validate:"required,gt=0"`
	CouponCode string `json:"coupon_code" validate:"max=30"` // optional
}

func (r *checkoutRequest) Normalize() {
	r.CouponCode = strings.ToUpper(strings.TrimSpace(r.CouponCode))
}

type itemResponse struct {
	ProductID      int64  `json:"product_id"`
	Name           string `json:"name"`
	UnitPricePaisa int64  `json:"unit_price_paisa"`
	Quantity       int    `json:"quantity"`
	LineTotalPaisa int64  `json:"line_total_paisa"`
}

type shipTo struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Line  string `json:"line"`
	City  string `json:"city"`
}

type orderResponse struct {
	ID            int64          `json:"id"`
	UserID        int64          `json:"user_id"`
	Status        string         `json:"status"`
	Items         []itemResponse `json:"items"`
	SubtotalPaisa int64          `json:"subtotal_paisa"`
	DiscountPaisa int64          `json:"discount_paisa"`
	TotalPaisa    int64          `json:"total_paisa"`
	CouponID      *int64         `json:"coupon_id"`
	ShipTo        shipTo         `json:"ship_to"`
	PaidAt        *time.Time     `json:"paid_at"`
	CreatedAt     time.Time      `json:"created_at"`
}

func toResponse(o Order) orderResponse {
	out := orderResponse{ID: o.ID, UserID: o.UserID, Status: o.Status, Items: make([]itemResponse, 0, len(o.Items)),
		SubtotalPaisa: o.SubtotalPaisa, DiscountPaisa: o.DiscountPaisa, TotalPaisa: o.TotalPaisa,
		CouponID: o.CouponID, ShipTo: shipTo{o.ShipName, o.ShipPhone, o.ShipLine, o.ShipCity},
		PaidAt: o.PaidAt, CreatedAt: o.CreatedAt}
	for _, it := range o.Items {
		out.Items = append(out.Items, itemResponse{ProductID: it.ProductID, Name: it.NameSnapshot,
			UnitPricePaisa: it.UnitPricePaisa, Quantity: it.Quantity, LineTotalPaisa: it.UnitPricePaisa * int64(it.Quantity)})
	}
	return out
}

type listResponse struct {
	Data []orderResponse `json:"data"`
	Meta httpx.Meta      `json:"meta"`
}

type statusRequest struct {
	Status string `json:"status" validate:"required,oneof=pending_payment paid processing shipped delivered cancelled refunded"`
}
