package address

import (
	"strings"
	"time"
)

type addressRequest struct {
	Name  string `json:"name" validate:"required,max=100"`
	Phone string `json:"phone" validate:"required,min=6,max=20"`
	Line  string `json:"line" validate:"required,max=200"`
	City  string `json:"city" validate:"required,max=50"`
}

func (r *addressRequest) Normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Phone = strings.TrimSpace(r.Phone)
	r.Line = strings.TrimSpace(r.Line)
	r.City = strings.TrimSpace(r.City)
}

func (r addressRequest) fields() Fields {
	return Fields{Name: r.Name, Phone: r.Phone, Line: r.Line, City: r.City}
}

type addressResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Line      string    `json:"line"`
	City      string    `json:"city"`
	CreatedAt time.Time `json:"created_at"`
}

func toResponse(a Address) addressResponse {
	return addressResponse{ID: a.ID, Name: a.Name, Phone: a.Phone, Line: a.Line, City: a.City, CreatedAt: a.CreatedAt}
}

type listResponse struct {
	Data []addressResponse `json:"data"`
}
