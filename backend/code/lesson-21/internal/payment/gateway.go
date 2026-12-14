package payment

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

var ErrGateway = errors.New("payment gateway unavailable")

// Gateway talks to the payment gateway's server.
type Gateway struct {
	URL     string // PAYMENT_GATEWAY_URL
	StoreID string // PAYMENT_STORE_ID: who we are at the gateway
	Secret  []byte // PAYMENT_SECRET: shared with the gateway, never sent
	Client  *http.Client
}

type sessionRequest struct {
	StoreID     string `json:"store_id"`
	TranID      string `json:"tran_id"`
	AmountPaisa int64  `json:"amount_paisa"`
	IPNURL      string `json:"ipn_url"`     // where the gateway sends the IPN
	SuccessURL  string `json:"success_url"` // where the browser goes after paying
	FailURL     string `json:"fail_url"`
}

// sign is HMAC-SHA256 of the exact body bytes with the shared secret, as
// "sha256=<hex>". Only someone who knows the secret can make it, and any
// change to the body (one digit of the amount) gives another signature.
func sign(secret, body []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// Verify checks a signature. hmac.Equal takes the same time whatever the
// input; a normal == stops at the first wrong byte, and that time
// difference would let an attacker guess a signature byte by byte.
func (g Gateway) Verify(body []byte, signature string) bool {
	return hmac.Equal([]byte(signature), []byte(sign(g.Secret, body)))
}

// StartSession asks the gateway for a payment page and returns its URL.
func (g Gateway) StartSession(ctx context.Context, sr sessionRequest) (string, error) {
	sr.StoreID = g.StoreID
	body, err := json.Marshal(sr)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.URL+"/api/session", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Fakepay-Signature", sign(g.Secret, body))
	resp, err := g.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrGateway, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: session: HTTP %d", ErrGateway, resp.StatusCode)
	}
	var out struct {
		GatewayURL string `json:"gateway_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("%w: %v", ErrGateway, err)
	}
	return out.GatewayURL, nil
}

// Validate asks the gateway, on our own connection, what it knows about
// val_id. A val_id it never made comes back with status INVALID.
func (g Gateway) Validate(ctx context.Context, valID string) (IPN, error) {
	q := url.Values{"val_id": {valID}, "store_id": {g.StoreID}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.URL+"/api/validate?"+q.Encode(), nil)
	if err != nil {
		return IPN{}, err
	}
	resp, err := g.Client.Do(req)
	if err != nil {
		return IPN{}, fmt.Errorf("%w: %v", ErrGateway, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return IPN{Status: "INVALID"}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return IPN{}, fmt.Errorf("%w: validate: HTTP %d", ErrGateway, resp.StatusCode)
	}
	var v IPN
	err = json.NewDecoder(resp.Body).Decode(&v)
	return v, err
}
