// Package report answers "how much did the shop sell?" for the owner and
// managers (report:read). It only reads the orders; it has no table.
package report

// Totals is a number of orders and the money in them, in paisa.
type Totals struct {
	Orders     int64 `json:"orders"`
	TotalPaisa int64 `json:"total_paisa"`
}

// Day is one day (in Dhaka) that had paid orders.
type Day struct {
	Date           string `json:"date"` // YYYY-MM-DD
	Orders         int64  `json:"orders"`
	TotalPaisa     int64  `json:"total_paisa"`
	RefundedOrders int64  `json:"refunded_orders"`
	RefundedPaisa  int64  `json:"refunded_paisa"`
}

// Product is one of the best sellers: how many were sold, and price x
// quantity before the order's coupon discount.
type Product struct {
	ProductID      int64  `json:"product_id"`
	Name           string `json:"name"`
	Quantity       int64  `json:"quantity"`
	LineTotalPaisa int64  `json:"line_total_paisa"`
}

// Sales is the whole report for the days From..To (both included).
type Sales struct {
	From              string    `json:"from"`
	To                string    `json:"to"`
	TimeZone          string    `json:"time_zone"`
	Sales             Totals    `json:"sales"`    // paid and kept
	Refunded          Totals    `json:"refunded"` // paid, then given back
	AverageOrderPaisa int64     `json:"average_order_paisa"`
	Days              []Day     `json:"days"` // only days with paid orders
	TopProducts       []Product `json:"top_products"`
}
