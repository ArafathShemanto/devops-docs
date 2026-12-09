package httpx

import (
	"errors"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"

	"github.com/go-playground/validator/v10"
)

// One validator for the whole app: it caches what it learns about each struct.
var validate = validator.New(validator.WithRequiredStructEnabled())

func init() {
	// Report the JSON name (price_cents), not the Go name (PriceCents).
	validate.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
}

// Normalizer is a request that cleans itself up (trims spaces, lowercases an
// email) before it is validated.
type Normalizer interface {
	Normalize()
}

// DecodeValid decodes the body like Decode, then checks the struct's
// validate tags. Bad JSON gets 400; values that break a rule get 422 with one
// message per field:
//
//	{"error": "name is required", "fields": {"name": "is required"}}
//
// It writes the response itself and returns false in both cases.
func DecodeValid(w http.ResponseWriter, r *http.Request, v any) bool {
	if !Decode(w, r, v) {
		return false
	}
	if n, ok := v.(Normalizer); ok {
		n.Normalize()
	}

	err := validate.Struct(v)
	if err == nil {
		return true
	}
	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		ServerError(w, r, err) // v is not a struct pointer: a bug in our code
		return false
	}

	fields := make(map[string]string, len(invalid))
	for _, fe := range invalid {
		// Namespace is "CreateRequest.items[0].quantity"; drop the type name.
		_, path, _ := strings.Cut(fe.Namespace(), ".")
		fields[path] = message(fe)
	}
	first := slices.Sorted(maps.Keys(fields))[0]
	JSON(w, http.StatusUnprocessableEntity, ErrorResponse{
		Error:  first + " " + fields[first],
		Fields: fields,
	})
	return false
}

// message turns one failed rule into words a user can act on.
func message(fe validator.FieldError) string {
	isText := fe.Kind() == reflect.String
	switch fe.Tag() {
	case "required":
		return "is required"
	case "max":
		if isText {
			return "must be at most " + fe.Param() + " characters"
		}
		return "must have at most " + fe.Param() + " items"
	case "min":
		if isText {
			return "must be at least " + fe.Param() + " characters"
		}
		return "must have at least " + fe.Param() + " items"
	case "gte":
		return "must be at least " + fe.Param()
	case "lte":
		return "must be at most " + fe.Param()
	case "gt":
		return "must be greater than " + fe.Param()
	case "email":
		return "must be a valid email address"
	case "startswith":
		return "must start with " + fe.Param()
	case "startsnotwith":
		return "must not start with " + fe.Param()
	default:
		return "is invalid"
	}
}
