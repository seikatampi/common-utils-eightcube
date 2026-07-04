package errs

import (
	"encoding/json"
	"fmt"
)

// ErrorResponse represents the structure of the error response
type ErrorResponse struct {
	StatusCode       int    `json:"status_code"`
	ErrorDescription string `json:"error_description"`
	Error            string `json:"error"`
}

func EventBritError(jsonData []byte) *ErrorResponse {
	var c ErrorResponse
	err := json.Unmarshal([]byte(jsonData), &c)
	if err != nil {
		fmt.Println("Error unmarshaling JSON:", err)
		return nil
	}
	return &c
}
