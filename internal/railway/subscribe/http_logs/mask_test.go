package http_logs

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

func TestMaskHttpLogPath(t *testing.T) {
	tests := map[string]struct{ path, want string }{
		"path suffix":       {"/mcp/example-value", "/mcp/:token"},
		"trailing segments": {"/mcp/example-value/", "/mcp/:token"},
		"nested under root": {"/.well-known/oauth-protected-resource/mcp/example-value", "/.well-known/oauth-protected-resource/mcp/:token"},
		"upper case":        {"/MCP/example-value", "/MCP/:token"},
		"encoded slash":     {"/mcp%2Fexample-value", "/mcp%2F:token"},
		"double slash":      {"/mcp//example-value", "/mcp/:token"},
		"no suffix":         {"/mcp", "/mcp"},
		"unrelated path":    {"/health/example-value", "/health/example-value"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			raw, err := json.Marshal(map[string]any{"path": tt.path, "httpStatus": 200, "method": "POST"})
			if err != nil {
				t.Fatal(err)
			}

			log, path, err := maskHttpLogPath(raw)
			if err != nil {
				t.Fatal(err)
			}

			if path != tt.want || gjson.GetBytes(log, "path").String() != tt.want {
				t.Errorf("got path %q and log %s, want %q", path, log, tt.want)
			}

			if tt.path != tt.want && strings.Contains(string(log), "example-value") {
				t.Errorf("log still holds the original value: %s", log)
			}

			if gjson.GetBytes(log, "httpStatus").Int() != 200 || gjson.GetBytes(log, "method").String() != "POST" {
				t.Errorf("other fields changed: %s", log)
			}
		})
	}
}

func TestMaskHttpLogPathRejectsUnreadablePath(t *testing.T) {
	for _, raw := range []string{`{"httpStatus":200}`, `{"path":["/mcp/example-value"]}`} {
		if log, _, err := maskHttpLogPath(json.RawMessage(raw)); err == nil || log != nil {
			t.Errorf("%s: expected an error and no log, got %s", raw, log)
		}
	}
}
