// Package cart is each customer's cart: what they want to buy and how
// many. Only roles with cart:use have one, and everyone sees only their
// own: every query says WHERE user_id = <the logged-in user>.
package cart

// Line is one row of cart_items (00005_cart.sql) joined with its product
// as the product is now: the cart shows today's price. The order (Lesson
// 18) keeps its own copy of the price at the moment of buying.
type Line struct {
	ProductID  int64
	Name       string
	Slug       string
	PricePaisa int64
	Quantity   int
	Stock      int
	Available  bool // still on sale: active and not deleted
}
