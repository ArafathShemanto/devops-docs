package product

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var (
	errBadCursor   = errors.New("invalid cursor")
	errCursorOrder = errors.New("cursor was made for another sort; send the same sort and order as before")
)

// A cursor says where the last page ended, so the next page starts right
// after it. It holds the sort, the last row's id and its sort value:
//
//	price|asc|4|249900  ->  base64url  ->  cHJpY2V8YXNjfDR8MjQ5OTAw
//
// The client sends it back as it is. The id breaks ties: two products with
// the same price still have one fixed order, so none is skipped or shown
// twice.
type cursor struct {
	id    int64
	value any // int64 price, time.Time created_at or string name
}

// nextCursor is the cursor for the page after p, the last row sent.
func nextCursor(f Filter, p Product) string {
	var v string
	switch f.Sort {
	case "price":
		v = strconv.FormatInt(p.PricePaisa, 10)
	case "name":
		v = p.Name
	default:
		v = p.CreatedAt.Format(time.RFC3339Nano)
	}
	s := fmt.Sprintf("%s|%s|%d|%s", f.Sort, f.Order, p.ID, v)
	return base64.RawURLEncoding.EncodeToString([]byte(s))
}

// parseCursor reads a cursor back. It must come from the same sort and
// order, or "after this row" would mean nothing.
func parseCursor(raw string, f Filter) (cursor, error) {
	b, err := base64.RawURLEncoding.DecodeString(raw)
	parts := strings.SplitN(string(b), "|", 4) // the value last: a name may hold "|"
	if err != nil || len(parts) != 4 {
		return cursor{}, errBadCursor
	}
	if parts[0] != f.Sort || parts[1] != f.Order {
		return cursor{}, errCursorOrder
	}
	c := cursor{value: parts[3]}
	c.id, err = strconv.ParseInt(parts[2], 10, 64)
	if err == nil {
		switch f.Sort {
		case "price":
			c.value, err = strconv.ParseInt(parts[3], 10, 64)
		case "created_at":
			c.value, err = time.Parse(time.RFC3339Nano, parts[3])
		}
	}
	if err != nil {
		return cursor{}, errBadCursor
	}
	return c, nil
}
