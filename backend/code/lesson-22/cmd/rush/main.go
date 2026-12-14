// Command rush is a crowd at the shop: many customers press "buy" at the
// same moment for a product with only a few left (Lesson 18).
//
//	go run ./cmd/rush              50 buyers, stock 10, product teddy-bear
//	go run ./cmd/rush -stock 3     the same with 3 left
//
// Start the API first (go run ./cmd/api in another terminal). The buyers
// are rush01@shop.test, rush02@shop.test, ...; they are made the first time.
// The owner (OWNER_EMAIL, OWNER_PASSWORD in .env) sets the stock.
//
// Since Lesson 22 the API lets one address log in only 20 times a minute,
// and all buyers here come from this one PC. For a rush, start the API
// with RATE_LIMITS=false (PowerShell: $env:RATE_LIMITS = "false").
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"slices"
	"sync"

	"github.com/joho/godotenv"
)

func main() {
	buyers := flag.Int("buyers", 50, "how many customers buy at once")
	stock := flag.Int("stock", 10, "how many are left before the rush")
	slug := flag.String("product", "teddy-bear", "the product everyone wants (slug)")
	flag.Parse()

	godotenv.Load() // HTTP_ADDR, OWNER_EMAIL, OWNER_PASSWORD
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "localhost:8095"
	}
	if err := run("http://"+addr+"/api/v1", *buyers, *stock, *slug); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type buyer struct {
	token     string
	addressID int64
}

func run(api string, n, stock int, slug string) error {
	owner, err := login(api, os.Getenv("OWNER_EMAIL"), os.Getenv("OWNER_PASSWORD"))
	if err != nil {
		return fmt.Errorf("owner login: %w", err)
	}
	var p struct {
		ID    int64 `json:"id"`
		Stock int   `json:"stock"`
	}
	if _, err := call("GET", api+"/products/"+slug, "", nil, &p); err != nil || p.ID == 0 {
		return fmt.Errorf("product %q not found", slug)
	}
	if code, err := call("PATCH", fmt.Sprintf("%s/products/%d/stock", api, p.ID), owner, map[string]int{"stock": stock}, nil); code != 200 {
		return fmt.Errorf("set stock: HTTP %d %v", code, err)
	}

	// Get every buyer ready: account, address, one in the cart.
	bs := make([]buyer, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { bs[i], errs[i] = prepare(api, i+1, p.ID) })
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}
	fmt.Printf("buyers: %d, stock before: %d\n", n, stock)

	// The rush: everyone waits at the start line, then all go at once.
	codes := make([]int, n)
	start := make(chan struct{})
	for i, b := range bs {
		wg.Go(func() {
			<-start
			codes[i], _ = call("POST", api+"/orders", b.token, map[string]int64{"address_id": b.addressID}, nil,
				"Idempotency-Key", rand.Text())
		})
	}
	close(start)
	wg.Wait()

	count := map[int]int{}
	for _, c := range codes {
		count[c]++
	}
	keys := make([]int, 0, len(count))
	for c := range count {
		keys = append(keys, c)
	}
	slices.Sort(keys)
	for _, c := range keys {
		fmt.Printf("%d: %d\n", c, count[c])
	}

	if _, err := call("GET", api+"/products/"+slug, "", nil, &p); err != nil {
		return err
	}
	fmt.Printf("stock after: %d\n", p.Stock)
	return nil
}

// prepare makes buyer number i ready to check out one of the product.
func prepare(api string, i int, productID int64) (buyer, error) {
	email := fmt.Sprintf("rush%02d@shop.test", i)
	reg := map[string]string{"name": fmt.Sprintf("Rush Buyer %02d", i), "email": email, "password": "rush-pass-123"}
	if code, err := call("POST", api+"/auth/register", "", reg, nil); code != 201 && code != 409 { // 409: made last time
		return buyer{}, fmt.Errorf("register %s: HTTP %d %v", email, code, err)
	}
	token, err := login(api, email, "rush-pass-123")
	if err != nil {
		return buyer{}, err
	}

	var as struct {
		Data []struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	if _, err := call("GET", api+"/addresses", token, nil, &as); err != nil {
		return buyer{}, err
	}
	b := buyer{token: token}
	if len(as.Data) > 0 {
		b.addressID = as.Data[0].ID
	} else {
		var a struct {
			ID int64 `json:"id"`
		}
		addr := map[string]string{"name": reg["name"], "phone": fmt.Sprintf("017000000%02d", i), "line": "Rush Lane", "city": "Dhaka"}
		if code, err := call("POST", api+"/addresses", token, addr, &a); code != 201 {
			return buyer{}, fmt.Errorf("address for %s: HTTP %d %v", email, code, err)
		}
		b.addressID = a.ID
	}

	if code, err := call("PUT", fmt.Sprintf("%s/cart/items/%d", api, productID), token, map[string]int{"quantity": 1}, nil); code != 200 {
		return buyer{}, fmt.Errorf("cart of %s: HTTP %d %v", email, code, err)
	}
	return b, nil
}

func login(api, email, password string) (string, error) {
	var t struct {
		AccessToken string `json:"access_token"`
	}
	code, err := call("POST", api+"/auth/login", "", map[string]string{"email": email, "password": password}, &t)
	if code == http.StatusTooManyRequests {
		return "", fmt.Errorf("login %s: HTTP 429: the API limits logins per address; start it with RATE_LIMITS=false for a rush", email)
	}
	if code != 200 {
		return "", fmt.Errorf("login %s: HTTP %d %v", email, code, err)
	}
	return t.AccessToken, nil
}

// call sends one JSON request and reads the JSON answer into out (if not
// nil). header is name, value pairs.
func call(method, url, token string, body, out any, header ...string) (int, error) {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return 0, err
		}
	}
	req, err := http.NewRequest(method, url, &buf)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if out != nil {
		err = json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode, err
}
