package api

import "fmt"

type ValidationError struct {
	Message string              `json:"message"`
	Errors  map[string][]string `json:"errors"`
}

func (e *ValidationError) Error() string {
	msg := e.Message + "\n"
	for field, errs := range e.Errors {
		for _, err := range errs {
			msg += fmt.Sprintf("  - %s: %s\n", field, err)
		}
	}
	return msg
}

type APIError struct {
	StatusCode int
	Message    string `json:"message"`
	Endpoint   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("[%d] %s — endpoint: %s", e.StatusCode, e.Message, e.Endpoint)
}

type ConnectionError struct {
	URL string
	Err error
}

func (e *ConnectionError) Error() string {
	return fmt.Sprintf("failed to connect to server [%s]: %v", e.URL, e.Err)
}

func (e *ConnectionError) Unwrap() error {
	return e.Err
}

type MarshalError struct {
	Err error
}

func (e *MarshalError) Error() string {
	return fmt.Sprintf("failed to marshal data to JSON: %v", e.Err)
}

func (e *MarshalError) Unwrap() error {
	return e.Err
}
