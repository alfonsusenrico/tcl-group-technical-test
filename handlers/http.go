package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type apiError struct {
	status  int
	code    string
	message string
	err     error
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type messageResponse struct {
	Message string `json:"message"`
}

func (e *apiError) Error() string {
	return e.message
}

func (e *apiError) Unwrap() error {
	return e.err
}

func newAPIError(status int, code, message string, err error) error {
	return &apiError{
		status:  status,
		code:    code,
		message: message,
		err:     err,
	}
}

func badRequest(code, message string, err error) error {
	return newAPIError(fiber.StatusBadRequest, code, message, err)
}

func conflict(code, message string, err error) error {
	return newAPIError(fiber.StatusConflict, code, message, err)
}

func notFound(code, message string, err error) error {
	return newAPIError(fiber.StatusNotFound, code, message, err)
}

func unsupportedMediaType(code, message string, err error) error {
	return newAPIError(fiber.StatusUnsupportedMediaType, code, message, err)
}

func ErrorHandler(c *fiber.Ctx, err error) error {
	status := fiber.StatusInternalServerError
	code := "internal_server_error"
	message := http.StatusText(status)

	var appErr *apiError
	if errors.As(err, &appErr) {
		status = appErr.status
		code = appErr.code
		message = appErr.message
	} else if fiberErr, ok := err.(*fiber.Error); ok {
		status = fiberErr.Code
		code = statusCodeToCode(fiberErr.Code)
		message = fiberErr.Message
	}

	return c.Status(status).JSON(errorResponse{
		Error: errorDetail{
			Code:    code,
			Message: message,
		},
	})
}

func statusCodeToCode(status int) string {
	switch status {
	case fiber.StatusBadRequest:
		return "bad_request"
	case fiber.StatusNotFound:
		return "not_found"
	case fiber.StatusMethodNotAllowed:
		return "method_not_allowed"
	case fiber.StatusUnsupportedMediaType:
		return "unsupported_media_type"
	default:
		return strings.ToLower(strings.ReplaceAll(http.StatusText(status), " ", "_"))
	}
}

func parseTaskID(rawID string) (int, error) {
	id, err := strconv.Atoi(rawID)
	if err != nil {
		return 0, badRequest("invalid_task_id", "task id must be a positive integer", err)
	}

	if id <= 0 {
		return 0, badRequest("invalid_task_id", "task id must be a positive integer", nil)
	}

	return id, nil
}

func parseJSONBody(c *fiber.Ctx, dest any) error {
	body := bytes.TrimSpace(c.Body())
	if len(body) == 0 {
		return badRequest("empty_request_body", "request body is required", nil)
	}

	contentType := c.Get(fiber.HeaderContentType)
	if contentType == "" {
		return unsupportedMediaType("unsupported_media_type", "Content-Type must be application/json", nil)
	}

	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return badRequest("invalid_content_type", "Content-Type header is invalid", err)
	}

	if mediaType != fiber.MIMEApplicationJSON {
		return unsupportedMediaType("unsupported_media_type", "Content-Type must be application/json", nil)
	}

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dest); err != nil {
		return badRequest("invalid_request_body", normalizeJSONError(err), err)
	}

	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); err != io.EOF {
		return badRequest("invalid_request_body", "request body must contain a single JSON object", err)
	}

	return nil
}

func normalizeJSONError(err error) string {
	switch e := err.(type) {
	case *json.SyntaxError:
		return "request body must contain valid JSON"
	case *json.UnmarshalTypeError:
		if e.Field != "" {
			return fmt.Sprintf("field %q has an invalid type", e.Field)
		}
		return "request body contains a field with an invalid type"
	default:
		if errors.Is(err, io.EOF) {
			return "request body is required"
		}

		if strings.HasPrefix(err.Error(), "json: unknown field ") {
			field := strings.TrimPrefix(err.Error(), "json: unknown field ")
			return fmt.Sprintf("field %s is not allowed", field)
		}

		return "request body must contain valid JSON"
	}
}
