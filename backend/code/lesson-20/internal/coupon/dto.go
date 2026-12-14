package coupon

import (
	"strings"
	"time"
)

type couponRequest struct {
	Code       string     `json:"code" validate:"required,min=3,max=30,alphanum"`
	PercentOff int        `json:"percent_off" validate:"required,gte=1,lte=90"`
	MaxUses    int        `json:"max_uses" validate:"required,gte=1"`
	ExpiresAt  *time.Time `json:"expires_at"` // optional, like "2027-01-31T23:59:59+06:00"
}

// Normalize: codes are upper case, so "eid10" and "EID10" are one coupon.
func (r *couponRequest) Normalize() {
	r.Code = strings.ToUpper(strings.TrimSpace(r.Code))
}

type couponResponse struct {
	ID         int64      `json:"id"`
	Code       string     `json:"code"`
	PercentOff int        `json:"percent_off"`
	MaxUses    int        `json:"max_uses"`
	UsedCount  int        `json:"used_count"`
	ExpiresAt  *time.Time `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

func toResponse(c Coupon) couponResponse {
	return couponResponse{ID: c.ID, Code: c.Code, PercentOff: c.PercentOff, MaxUses: c.MaxUses,
		UsedCount: c.UsedCount, ExpiresAt: c.ExpiresAt, CreatedAt: c.CreatedAt}
}
