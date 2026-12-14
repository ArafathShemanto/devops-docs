// Package coupon is discount codes like EID10: a percent off the whole
// order, for a limited number of uses. Managers make them (coupon:write);
// checkout spends them (Lesson 18).
package coupon

import "time"

// Coupon is one row of the coupons table (00006_coupons_orders.sql).
type Coupon struct {
	ID         int64
	Code       string // always upper case: EID10
	PercentOff int    // 1-90
	MaxUses    int
	UsedCount  int
	ExpiresAt  *time.Time // nil = never
	CreatedAt  time.Time
}

// Fields is what coupon:write may set. UsedCount only grows at checkout.
type Fields struct {
	Code       string
	PercentOff int
	MaxUses    int
	ExpiresAt  *time.Time
}
