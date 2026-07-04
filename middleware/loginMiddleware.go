package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"gitlab.nzminds.in/avrox-ai/backend/common-utils/logger"
	"go.uber.org/zap"
)

// LoggingMiddleware logs details of every HTTP request, including path, method, headers, request body, and other information.
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()
		// Extract request path, method, and headers
		requestPath := r.URL.Path
		requestMethod := r.Method
		requestHeaders := r.Header
		// Read and log the request body
		var requestBody map[string]interface{}
		bodyBytes, err := io.ReadAll(r.Body)
		if err == nil && len(bodyBytes) > 0 {
			// Restore the io.ReadCloser to its original state
			r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			// Try to parse JSON if possible
			if jsonErr := json.Unmarshal(bodyBytes, &requestBody); jsonErr != nil {
				// If it fails, log the raw body
				requestBody = map[string]interface{}{"raw": string(bodyBytes)}
			}
		} else {
			requestBody = map[string]interface{}{"message": "no body"}
		}
		// Log the request details using zap
		logger.Info("Incoming HTTP request",
			zap.String("path", requestPath),
			zap.String("method", requestMethod),
			zap.Any("headers", requestHeaders),
			zap.Any("body", requestBody),
			zap.Time("timestamp", startTime),
		)
		// Call the next handler
		next.ServeHTTP(w, r)
		// Log additional details after the request has been processed
		duration := time.Since(startTime)
		logger.Info("Request processed",
			zap.String("path", requestPath),
			zap.String("method", requestMethod),
			zap.Duration("duration", duration),
			zap.Time("finished_at", time.Now()),
		)
	})
}
