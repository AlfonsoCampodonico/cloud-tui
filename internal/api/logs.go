package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// decodeLogs handles log responses from the API. The API may return logs as:
// - A JSON:API collection: {"data": [{"attributes": {...}}, ...]}
// - A JSON:API single resource: {"data": {"attributes": {...}}}
// - A plain array of strings or lines
// This function handles all shapes gracefully.
func decodeLogs(resp *http.Response) ([]string, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading log response: %w", err)
	}

	if len(body) == 0 {
		return nil, nil
	}

	// Try to parse as a JSON envelope with "data" field.
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		// Not JSON — treat entire body as plain text log lines.
		return splitLines(string(body)), nil
	}

	if len(envelope.Data) == 0 {
		return nil, nil
	}

	// Determine if data is an array or object.
	trimmed := strings.TrimSpace(string(envelope.Data))
	if len(trimmed) == 0 || trimmed == "null" {
		return nil, nil
	}

	if trimmed[0] == '[' {
		// Array of resources.
		var entries []logEntry
		if err := json.Unmarshal(envelope.Data, &entries); err != nil {
			// Maybe it's an array of strings.
			var lines []string
			if err2 := json.Unmarshal(envelope.Data, &lines); err2 != nil {
				return nil, fmt.Errorf("decoding log entries: %w", err)
			}
			return lines, nil
		}
		return formatLogEntries(entries), nil
	}

	// Single object.
	var entry logEntry
	if err := json.Unmarshal(envelope.Data, &entry); err != nil {
		// Maybe the data field itself is a string or other shape.
		// Try decoding attributes directly from the top-level response.
		var flat struct {
			Output string   `json:"output"`
			Logs   []string `json:"logs"`
		}
		if err2 := json.Unmarshal(body, &flat); err2 == nil {
			if flat.Output != "" {
				return splitLines(flat.Output), nil
			}
			if len(flat.Logs) > 0 {
				return flat.Logs, nil
			}
		}
		return nil, fmt.Errorf("decoding log entry: %w", err)
	}
	return formatLogEntries([]logEntry{entry}), nil
}

type logEntry struct {
	Attributes struct {
		Message   string `json:"message"`
		Timestamp string `json:"timestamp"`
	} `json:"attributes"`
}

func formatLogEntries(entries []logEntry) []string {
	logs := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.Attributes.Message == "" && e.Attributes.Timestamp == "" {
			continue
		}
		if e.Attributes.Timestamp != "" {
			logs = append(logs, fmt.Sprintf("[%s] %s", e.Attributes.Timestamp, e.Attributes.Message))
		} else {
			logs = append(logs, e.Attributes.Message)
		}
	}
	return logs
}

func splitLines(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}
