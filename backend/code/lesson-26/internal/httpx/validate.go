package httpx

import (
	"errors"
	"maps"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/go-playground/validator/v10"
)

// One validator for the whole app: it remembers what it learned about each
// struct, so the second check of the same type is fast.
var validate = validator.New(validator.WithRequiredStructEnabled())

func init() {
	// Report the JSON name (price_paisa), not the Go name (PricePaisa).
	validate.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	// slug: the part of a URL that names a thing, like "mobile-phones".
	validate.RegisterValidation("slug", func(fl validator.FieldLevel) bool {
		return slugRE.MatchString(fl.Field().String())
	})
}

// Lowercase letters and digits, single hyphens between them.
var slugRE = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Normalizer is a request that cleans itself up (trims spaces, lowercases an
// email) before it is checked.
type Normalizer interface {
	Normalize()
}

// DecodeValid decodes the body like Decode, then checks the struct's
// validate tags. Bad JSON gets 400. JSON that breaks a rule gets 422 with
// one message per field. In both cases it answers itself and returns false.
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
		// Namespace is "echoRequest.items[0].quantity"; drop the type name.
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

// message turns one broken rule into words a user can act on.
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
	case "oneof":
		return "must be one of: " + fe.Param()
	case "slug":
		return "must be lowercase letters, digits and hyphens, like mobile-phones"
	case "alphanum":
		return "must be letters and digits only"
	default:
		return "is invalid"
	}
}
