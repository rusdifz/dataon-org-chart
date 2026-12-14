package web

import (
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type errorDetail struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Message string `json:"message"`
}

// Response is the standard API envelope.
type Response struct {
	Success    bool                `json:"success"`
	Message    string              `json:"message"`
	Data       any                 `json:"data,omitempty"`
	Error      *errorDetail        `json:"error,omitempty"`
	Pagination *PaginationResponse `json:"pagination,omitempty"`
}

// SwaggerResponseSuccess is used only for Swagger documentation.
type SwaggerResponseSuccess struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// SwaggerResponseSuccessWithPagination is used only for Swagger documentation.
type SwaggerResponseSuccessWithPagination struct {
	Success    bool                `json:"success"`
	Message    string              `json:"message"`
	Data       any                 `json:"data"`
	Pagination *PaginationResponse `json:"pagination"`
}

// SwaggerResponseError is used only for Swagger documentation.
type SwaggerResponseError struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Error   errorDetail `json:"error"`
}

// ResponseSuccess writes a 200 JSON success response.
func ResponseSuccess(ctx *fiber.Ctx, message string, data any) error {
	return ctx.Status(fiber.StatusOK).JSON(Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// ResponseSuccessWithPagination writes a 200 JSON success response with pagination.
func ResponseSuccessWithPagination(ctx *fiber.Ctx, message string, data any, pagination *PaginationResponse) error {
	return ctx.Status(fiber.StatusOK).JSON(Response{
		Success:    true,
		Message:    message,
		Data:       data,
		Pagination: pagination,
	})
}

// ResponseError writes an appropriate error JSON response.
func ResponseError(ctx *fiber.Ctx, err error) error {
	resp := Response{Success: false}

	switch e := err.(type) {
	case *ErrorCustom:
		resp.Message = e.Message
		resp.Error = &errorDetail{Code: e.CustomCode, Name: e.CodeName, Message: e.Message}
		return ctx.Status(e.StatusCode).JSON(resp)

	case validator.ValidationErrors:
		resp.Message = "Validation failed"
		resp.Error = &errorDetail{
			Code:    ErrValidationFailed,
			Name:    "VALIDATION_FAILED",
			Message: e.Error(),
		}
		return ctx.Status(fiber.StatusBadRequest).JSON(resp)

	case *fiber.Error:
		resp.Message = e.Message
		resp.Error = &errorDetail{Code: ErrInternalServer, Name: "FIBER_ERROR", Message: e.Message}
		return ctx.Status(e.Code).JSON(resp)

	default:
		// If the error message is a known error code (format "HTTP_STATUS-MODULE-CODE"),
		// parse the HTTP status from the prefix and build the response automatically.
		// This allows usecases to return errors.New(web.ErrXxx) without importing HTTP concerns.
		if msg, ok := errorMessage[err.Error()]; ok {
			status := fiber.StatusInternalServerError
			if parts := strings.SplitN(err.Error(), "-", 2); len(parts) == 2 {
				if s, err := strconv.Atoi(parts[0]); err == nil {
					status = s
				}
			}
			resp.Message = msg.Message
			resp.Error = &errorDetail{Code: err.Error(), Name: msg.CodeName, Message: msg.Message}
			return ctx.Status(status).JSON(resp)
		}
		resp.Message = "Internal server error"
		resp.Error = &errorDetail{Code: ErrInternalServer, Name: "INTERNAL_SERVER_ERROR", Message: err.Error()}
		return ctx.Status(fiber.StatusInternalServerError).JSON(resp)
	}
}
