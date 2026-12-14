package info

import (
	"net/http"
	"strings"

	"shopapi/internal/httpx"
)

// echoRequest is a practice body for the validation rules. Each validate
// tag is one rule; a broken rule becomes a 422 field message.
type echoRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=50"`
	Email    string `json:"email" validate:"required,email,max=254"`
	Quantity int    `json:"quantity" validate:"gte=1,lte=20"`
}

// Normalize cleans the input before the rules run: "  Rahim " is "Rahim",
// "Rahim@Example.COM" is "rahim@example.com".
func (r *echoRequest) Normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
}

func (h *Handler) echo(w http.ResponseWriter, r *http.Request) {
	var req echoRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	httpx.JSON(w, http.StatusOK, req)
}
