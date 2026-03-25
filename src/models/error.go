package models

// CustomError represents a custom error
// with a specific error code and message.
type CustomError struct {
    Code    int    `json:"code"
    Error   string `json:"error"
}

// NewCustomError returns a new custom error
// with the given error code and message.
func NewCustomError(code int, message string) *CustomError {
    return &CustomError{
        Code: code,
        Error: message,
    }
}

// Error returns the error message.
func (e *CustomError) Error() string {
    return e.Error
}

// ErrorCode returns the error code.
func (e *CustomError) ErrorCode() int {
    return e.Code
}

// InvalidRequestError represents an invalid request error.
var InvalidRequestError = NewCustomError(400, "Invalid request")

// InternalServerError represents an internal server error.
var InternalServerError = NewCustomError(500, "Internal server error")

// NotFoundError represents a not found error.
var NotFoundError = NewCustomError(404, "Not found")
