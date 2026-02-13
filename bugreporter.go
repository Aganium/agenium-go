package agenium

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"time"
)

var (
	bugServer = getEnvOrDefault("BUG_REPORT_URL", "http://130.185.123.153:3100")
	bugToken  = os.Getenv("BUG_REPORT_TOKEN")
)

func getEnvOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// BugReport represents a bug report to send to the monitoring server.
type BugReport struct {
	Source     string                 `json:"source"`
	Severity  string                 `json:"severity"`
	ErrorType string                 `json:"errorType"`
	ErrorCode string                 `json:"errorCode"`
	Message   string                 `json:"message"`
	Stack     string                 `json:"stackTrace,omitempty"`
	Service   string                 `json:"service"`
	Version   string                 `json:"version"`
	Endpoint  string                 `json:"endpoint,omitempty"`
	Context   map[string]interface{} `json:"context,omitempty"`
	Timestamp string                 `json:"timestamp"`
}

// ReportBug sends a bug report (fire and forget).
func ReportBug(severity, errorType, errorCode, message, service string, context map[string]interface{}) {
	if bugToken == "" {
		return
	}
	go func() {
		report := BugReport{
			Source: "agenium", Severity: severity, ErrorType: errorType,
			ErrorCode: errorCode, Message: message, Service: service,
			Version: "0.1.0", Context: context, Timestamp: time.Now().UTC().Format(time.RFC3339),
		}
		body, _ := json.Marshal(report)
		req, err := http.NewRequest("POST", bugServer+"/api/bug-reports", bytes.NewReader(body))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+bugToken)
		client := &http.Client{Timeout: 5 * time.Second}
		client.Do(req) //nolint:errcheck
	}()
}
