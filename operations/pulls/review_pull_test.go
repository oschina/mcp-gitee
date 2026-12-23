package pulls

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitee.com/oschina/mcp-gitee/utils"
	"github.com/mark3labs/mcp-go/mcp"
)

func TestManagePullReviewActions(t *testing.T) {
	tests := []struct {
		name   string
		action string
		method string
		path   string
		extra  map[string]any
	}{
		{
			name:   "approve",
			action: "approve",
			method: http.MethodPost,
			path:   "/repos/oschina/mcp-gitee/pulls/20/review",
			extra:  map[string]any{"force": true},
		},
		{
			name:   "cancel",
			action: "cancel",
			method: http.MethodPatch,
			path:   "/repos/oschina/mcp-gitee/pulls/20/assignees",
			extra:  map[string]any{"reset_all": true},
		},
		{
			name:   "test_pass",
			action: "test_pass",
			method: http.MethodPost,
			path:   "/repos/oschina/mcp-gitee/pulls/20/test",
			extra:  map[string]any{"force": true},
		},
		{
			name:   "test_cancel",
			action: "test_cancel",
			method: http.MethodPatch,
			path:   "/repos/oschina/mcp-gitee/pulls/20/testers",
			extra:  map[string]any{"reset_all": true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath, gotAuth string
			var gotBody map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod = r.Method
				gotPath = r.URL.Path
				gotAuth = r.Header.Get("Authorization")
				data, _ := io.ReadAll(r.Body)
				_ = json.Unmarshal(data, &gotBody)
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{}`))
			}))
			defer server.Close()
			utils.SetApiBase(server.URL)
			t.Cleanup(func() { utils.SetApiBase("") })

			args := map[string]any{
				"action": tt.action,
				"owner":  "oschina",
				"repo":   "mcp-gitee",
				"number": 20,
			}
			for k, v := range tt.extra {
				args[k] = v
			}

			ctx := context.WithValue(context.Background(), "access_token", "test-token")
			result, err := ManagePullReviewHandleFunc(ctx, mcp.CallToolRequest{
				Params: mcp.CallToolParams{Name: ManagePullReviewToolName, Arguments: args},
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result == nil || result.IsError {
				t.Fatalf("unexpected tool error: %#v", result)
			}
			if gotMethod != tt.method || gotPath != tt.path {
				t.Errorf("request = %s %s, want %s %s", gotMethod, gotPath, tt.method, tt.path)
			}
			if gotAuth != "Bearer test-token" {
				t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer test-token")
			}
			for k, want := range tt.extra {
				if got := gotBody[k]; got != want {
					t.Errorf("body[%q] = %v, want %v", k, got, want)
				}
			}
		})
	}
}

func TestManagePullReviewRejectsUnknownAction(t *testing.T) {
	result, err := ManagePullReviewHandleFunc(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: ManagePullReviewToolName,
			Arguments: map[string]any{
				"action": "unknown",
				"owner":  "oschina",
				"repo":   "mcp-gitee",
				"number": 20,
			},
		},
	})
	if err == nil {
		t.Fatal("expected an error for an unknown action")
	}
	if result == nil || !result.IsError {
		t.Fatalf("expected a tool error, got %#v", result)
	}
}
