package httpx

import (
	"net/http"
	"strconv"
)

// PathID reads {id} from the URL, as in /api/v1/categories/{id}. If it is
// not a positive number, no such row can exist: it answers 404 itself and
// returns false.
func PathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		Error(w, http.StatusNotFound, "not found")
		return 0, false
	}
	return id, true
}
