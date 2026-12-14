package cart

type addRequest struct {
	ProductID int64 `json:"product_id" validate:"required,gt=0"`
	Quantity  int   `json:"quantity" validate:"required,gte=1,lte=20"`
}

type setRequest struct {
	Quantity int `json:"quantity" validate:"required,gte=1,lte=20"`
}

type itemResponse struct {
	ProductID      int64  `json:"product_id"`
	Name           string `json:"name"`
	Slug           string `json:"slug"`
	UnitPricePaisa int64  `json:"unit_price_paisa"`
	Quantity       int    `json:"quantity"`
	LineTotalPaisa int64  `json:"line_total_paisa"`
	Stock          int    `json:"stock"`
	Available      bool   `json:"available"`
}

type cartResponse struct {
	Items         []itemResponse `json:"items"`
	ItemCount     int            `json:"item_count"`
	SubtotalPaisa int64          `json:"subtotal_paisa"`
}

// toResponse adds up the cart in whole paisa (integers: no rounding, ever).
// A product that is no longer on sale stays in the list, marked
// available: false, and is not counted.
func toResponse(ls []Line) cartResponse {
	out := cartResponse{Items: make([]itemResponse, 0, len(ls))}
	for _, l := range ls {
		lineTotal := l.PricePaisa * int64(l.Quantity)
		out.Items = append(out.Items, itemResponse{
			ProductID: l.ProductID, Name: l.Name, Slug: l.Slug, UnitPricePaisa: l.PricePaisa,
			Quantity: l.Quantity, LineTotalPaisa: lineTotal, Stock: l.Stock, Available: l.Available,
		})
		if l.Available {
			out.ItemCount += l.Quantity
			out.SubtotalPaisa += lineTotal
		}
	}
	return out
}
