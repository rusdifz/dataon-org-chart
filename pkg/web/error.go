package web

import "github.com/gofiber/fiber/v2"

// Error code format: "HTTP_STATUS-MODULE-CODE"
//
// Reserve 00 for generic errors that can be raised from any service. The shared
// master-data domains own the following module numbers:
//
//	00 = generic
//	01 = country
//	02 = currency
//	03 = language
//	04 = bank
//	05 = global_setting
//	06 = exchange_rate
//
// (`example`/`gateway` below are boilerplate templates; their codes are
// placeholders that will be removed once the master domains are in place.)
const (
	ErrInvalidBodyRequest   = "400-00-001"
	ErrValidationFailed     = "400-00-002"
	ErrEmptyUpdateBody      = "400-00-003"
	ErrInvalidUploadFile    = "400-00-004"
	ErrUnauthorized         = "401-00-001"
	ErrMissingBearerToken   = "401-00-002"
	ErrForbidden            = "403-00-001"
	ErrNotFound             = "404-00-001"
	ErrUploadTooLarge       = "413-00-001"
	ErrUnsupportedMediaType = "415-00-001"
	ErrInternalServer       = "500-00-001"
	ErrUploadFailed         = "500-00-002"

	// Example service (template placeholder)
	ErrItemNotFound      = "404-99-001"
	ErrItemAlreadyExists = "409-99-001"
	ErrInvalidItemPrice  = "400-99-001"

	// Country (01)
	ErrCountryNotFound      = "404-01-001"
	ErrCountryAlreadyExists = "409-01-001"

	// Currency (02)
	ErrCurrencyNotFound      = "404-02-001"
	ErrCurrencyAlreadyExists = "409-02-001"

	// Language (03)
	ErrLanguageNotFound      = "404-03-001"
	ErrLanguageAlreadyExists = "409-03-001"

	// Bank (04)
	ErrBankNotFound = "404-04-001"

	// Global setting (05)
	ErrGlobalSettingNotFound     = "404-05-001"
	ErrGlobalSettingDuplicateKey = "409-05-001"
	ErrGlobalSettingInvalidValue = "400-05-001"

	// Exchange rate (06)
	ErrExchangeRateUnavailable = "404-06-001"
)

type customErrorMessage struct {
	CodeName string
	Message  string
}

var errorMessage = map[string]customErrorMessage{
	ErrInvalidBodyRequest:   {CodeName: "INVALID_BODY_REQUEST", Message: "Invalid body request"},
	ErrValidationFailed:     {CodeName: "VALIDATION_FAILED", Message: "Validation failed"},
	ErrEmptyUpdateBody:      {CodeName: "EMPTY_UPDATE_BODY", Message: "Update body must contain at least one field"},
	ErrInvalidUploadFile:    {CodeName: "INVALID_UPLOAD_FILE", Message: "Upload file is missing or unreadable"},
	ErrUnauthorized:         {CodeName: "UNAUTHORIZED", Message: "Unauthorized"},
	ErrMissingBearerToken:   {CodeName: "MISSING_BEARER_TOKEN", Message: "Missing or malformed Authorization header"},
	ErrForbidden:            {CodeName: "FORBIDDEN", Message: "Forbidden"},
	ErrNotFound:             {CodeName: "NOT_FOUND", Message: "Resource not found"},
	ErrUploadTooLarge:       {CodeName: "UPLOAD_TOO_LARGE", Message: "Uploaded file exceeds the size limit for this category"},
	ErrUnsupportedMediaType: {CodeName: "UNSUPPORTED_MEDIA_TYPE", Message: "Uploaded file's media type is not allowed for this category"},
	ErrInternalServer:       {CodeName: "INTERNAL_SERVER_ERROR", Message: "Internal server error"},
	ErrUploadFailed:         {CodeName: "UPLOAD_FAILED", Message: "Failed to persist uploaded file to storage"},

	ErrItemNotFound:      {CodeName: "ITEM_NOT_FOUND", Message: "Item not found"},
	ErrItemAlreadyExists: {CodeName: "ITEM_ALREADY_EXISTS", Message: "Item already exists"},
	ErrInvalidItemPrice:  {CodeName: "INVALID_ITEM_PRICE", Message: "Item price must be a positive decimal"},

	ErrCountryNotFound:      {CodeName: "COUNTRY_NOT_FOUND", Message: "Country not found"},
	ErrCountryAlreadyExists: {CodeName: "COUNTRY_ALREADY_EXISTS", Message: "Country already exists"},

	ErrCurrencyNotFound:      {CodeName: "CURRENCY_NOT_FOUND", Message: "Currency not found"},
	ErrCurrencyAlreadyExists: {CodeName: "CURRENCY_ALREADY_EXISTS", Message: "Currency already exists"},

	ErrLanguageNotFound:      {CodeName: "LANGUAGE_NOT_FOUND", Message: "Language not found"},
	ErrLanguageAlreadyExists: {CodeName: "LANGUAGE_ALREADY_EXISTS", Message: "Language already exists"},

	ErrBankNotFound: {CodeName: "BANK_NOT_FOUND", Message: "Bank not found"},

	ErrGlobalSettingNotFound:     {CodeName: "GLOBAL_SETTING_NOT_FOUND", Message: "Global setting not found"},
	ErrGlobalSettingDuplicateKey: {CodeName: "GLOBAL_SETTING_DUPLICATE_KEY", Message: "Global setting key already exists"},
	ErrGlobalSettingInvalidValue: {CodeName: "GLOBAL_SETTING_INVALID_VALUE", Message: "Global setting value is invalid for this key"},

	ErrExchangeRateUnavailable: {CodeName: "EXCHANGE_RATE_UNAVAILABLE", Message: "Exchange rate unavailable for the requested pair"},
}

// ErrorCustom holds a structured HTTP + custom error.
type ErrorCustom struct {
	StatusCode int
	CustomCode string
	CodeName   string
	Message    string
}

func (e *ErrorCustom) Error() string { return e.Message }

// CustomHTTPError builds an ErrorCustom from a known error code string.
func CustomHTTPError(httpStatus int, customCode string) *ErrorCustom {
	msg, ok := errorMessage[customCode]
	if !ok {
		msg = customErrorMessage{CodeName: "UNKNOWN_ERROR", Message: "Unknown error"}
	}
	return &ErrorCustom{
		StatusCode: httpStatus,
		CustomCode: customCode,
		CodeName:   msg.CodeName,
		Message:    msg.Message,
	}
}

// NotFound is a convenience wrapper for 404 errors.
func NotFound(customCode string) *ErrorCustom {
	return CustomHTTPError(fiber.StatusNotFound, customCode)
}

// BadRequest is a convenience wrapper for 400 errors.
func BadRequest(customCode string) *ErrorCustom {
	return CustomHTTPError(fiber.StatusBadRequest, customCode)
}
