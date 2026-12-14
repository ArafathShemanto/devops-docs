package report

import (
	"context"
	"time"
	_ "time/tzdata" // the time zone database inside the binary (see dhaka)

	"gorm.io/gorm"
)

// Zone is the shop's clock. A day in a report is a day in Dhaka: an order
// paid at 01:00 on the 15th in Dhaka is still the 14th in UTC.
const Zone = "Asia/Dhaka"

// MaxDays keeps one request from reading years of orders.
const MaxDays = 366

// dhaka is Zone as a Go location. A Windows PC without Go, or a small Linux
// server, may have no zone files; time/tzdata (imported above) puts them in
// the binary, so loading cannot fail there.
var dhaka = func() *time.Location {
	loc, err := time.LoadLocation(Zone)
	if err != nil {
		panic(err)
	}
	return loc
}()

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// An order counts on the day it was paid (paid_at, in Dhaka):
//   - paid, processing, shipped, delivered: a sale (the shop keeps the money)
//   - refunded: paid, then given back; shown apart, still on its paid day
//   - pending_payment, cancelled: never paid (only unpaid orders can be
//     cancelled), so not in the report at all
//
// The zone name is written here as well as in Zone: keep the two the same.
const daysSQL = `SELECT to_char(paid_at AT TIME ZONE 'Asia/Dhaka', 'YYYY-MM-DD') AS date,
	count(*) FILTER (WHERE status <> 'refunded') AS orders,
	coalesce(sum(total_paisa) FILTER (WHERE status <> 'refunded'), 0) AS total_paisa,
	count(*) FILTER (WHERE status = 'refunded') AS refunded_orders,
	coalesce(sum(total_paisa) FILTER (WHERE status = 'refunded'), 0) AS refunded_paisa
FROM orders
WHERE paid_at >= ? AND paid_at < ?
	AND status IN ('paid', 'processing', 'shipped', 'delivered', 'refunded')
GROUP BY 1
ORDER BY 1`

// topSQL: the 5 products sold most often, refunded orders left out.
const topSQL = `SELECT oi.product_id, p.name, sum(oi.quantity) AS quantity,
	sum(oi.unit_price_paisa * oi.quantity) AS line_total_paisa
FROM order_items oi
JOIN orders o ON o.id = oi.order_id
JOIN products p ON p.id = oi.product_id
WHERE o.paid_at >= ? AND o.paid_at < ?
	AND o.status IN ('paid', 'processing', 'shipped', 'delivered')
GROUP BY oi.product_id, p.name
ORDER BY quantity DESC, oi.product_id
LIMIT 5`

// Sales reads the report for the days from..to. Both are the start of a
// day in Dhaka (the handler makes them so).
func (s *Service) Sales(ctx context.Context, from, to time.Time) (Sales, error) {
	start, end := from, to.AddDate(0, 0, 1) // end = the start of the day after: to is included
	rep := Sales{From: from.Format(time.DateOnly), To: to.Format(time.DateOnly), TimeZone: Zone}

	db := s.db.WithContext(ctx)
	if err := db.Raw(daysSQL, start, end).Scan(&rep.Days).Error; err != nil {
		return Sales{}, err
	}
	if err := db.Raw(topSQL, start, end).Scan(&rep.TopProducts).Error; err != nil {
		return Sales{}, err
	}

	// The totals are the days added up: one query less, and they always match.
	for _, d := range rep.Days {
		rep.Sales.Orders += d.Orders
		rep.Sales.TotalPaisa += d.TotalPaisa
		rep.Refunded.Orders += d.RefundedOrders
		rep.Refunded.TotalPaisa += d.RefundedPaisa
	}
	if rep.Sales.Orders > 0 {
		rep.AverageOrderPaisa = rep.Sales.TotalPaisa / rep.Sales.Orders // rounded down
	}
	return rep, nil
}
