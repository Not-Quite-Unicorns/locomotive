package http_logs

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/tidwall/sjson"
)

// mcpPathSuffix matches everything after /mcp/, which identifies the caller.
var mcpPathSuffix = regexp.MustCompile(`(?i)(/mcp(?:/|%2f)).+`)

func maskPath(path string) string {
	return mcpPathSuffix.ReplaceAllString(path, "${1}:token")
}

// maskHttpLogPath returns the log with its path masked, along with the masked path.
// Every output format is built from these two values.
func maskHttpLogPath(log json.RawMessage) (json.RawMessage, string, error) {
	path, err := getStringAttributeFromHttpLog(log, "path")
	if err != nil {
		return nil, "", err
	}

	masked := maskPath(path)
	if masked == path {
		return log, path, nil
	}

	maskedLog, err := sjson.SetBytes(log, "path", masked)
	if err != nil {
		return nil, "", fmt.Errorf("failed to set masked path: %w", err)
	}

	return maskedLog, masked, nil
}
