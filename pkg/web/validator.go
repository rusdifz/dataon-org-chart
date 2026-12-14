package web

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

// usernamePattern enforces the project-wide username format:
//   - First char must be an ASCII letter (a-z or A-Z).
//   - Remaining chars (2–19) drawn from [a-zA-Z0-9_.].
//   - Total length 3–20.
//
// Rejects spaces, other special characters, and leading digits / `_` /
// `.`. Applied to talent + admin DTOs via the `username` validate tag.
// Iframe-side `UpsertUserRequest.Username` is intentionally exempt —
// those usernames originate from third-party brand backends and stay
// free-form.
var usernamePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_.]{2,19}$`)

func init() {
	validate = validator.New()
	// Custom `username` tag — usage: validate:"required,username".
	// RegisterValidation returns an error only if the tag is reserved or
	// the fn is nil; both are statically true here, so the error is
	// safe to ignore.
	_ = validate.RegisterValidation("username", func(fl validator.FieldLevel) bool {
		return usernamePattern.MatchString(fl.Field().String())
	})
}

// Validator returns the shared validator instance.
func Validator() *validator.Validate {
	return validate
}

// ValidateStruct validates a struct and returns an error if validation fails.
func ValidateStruct(s any) error {
	return validate.Struct(s)
}
