// Package order is what customers bought. Checkout turns a cart into an
// order (Lesson 18); then the order moves through its statuses.
package order

import (
	"slices"
	"time"
)

// The statuses an order can have (the CHECK in 00006_coupons_orders.sql).
const (
	PendingPayment = "pending_payment"
	Paid           = "paid"
	Processing     = "processing"
	Shipped        = "shipped"
	Delivered      = "delivered"
	Cancelled      = "cancelled"
	Refunded       = "refunded"
)

var statuses = []string{PendingPayment, Paid, Processing, Shipped, Delivered, Cancelled, Refunded}

func validStatus(s string) bool { return slices.Contains(statuses, s) }

// Order is one row of the orders table. The ship_* columns and the items
// are copies made at checkout: changing an address or a price later must
// not change an order that was already placed.
type Order struct {
	ID             int64
	UserID         int64
	Status         string
	SubtotalPaisa  int64
	DiscountPaisa  int64
	TotalPaisa     int64
	CouponID       *int64
	ShipName       string
	ShipPhone      string
	ShipLine       string
	ShipCity       string
	IdempotencyKey string
	RequestHash    string
	PaidAt         *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time

	Items []Item // has many: order_items.order_id
}

// Item is one row of order_items: the product's name and price as they
// were at the moment of buying.
type Item struct {
	OrderID        int64 `gorm:"primaryKey"`
	ProductID      int64 `gorm:"primaryKey"`
	NameSnapshot   string
	UnitPricePaisa int64
	Quantity       int
}

func (Item) TableName() string { return "order_items" }

// Input is what the customer sends to checkout.
type Input struct {
	AddressID  int64
	CouponCode string
}

// Viewer is who asks to see orders. All = order:read_all (staff and up);
// everyone else sees only their own.
type Viewer struct {
	UserID int64
	All    bool
}

// Filter is the query of GET /orders. UserID 0 = every customer.
type Filter struct {
	UserID int64
	Status string
}
