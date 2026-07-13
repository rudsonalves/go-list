package sharederrors

import "fmt"

type AppError struct {
	Code    string
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Code, e.Err)
	}

	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewNotFound(message string, err error) *AppError {
	return &AppError{
		Code:    ErrCodeNotFound,
		Message: message,
		Err:     err,
	}
}
