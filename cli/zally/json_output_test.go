package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zalando/zally/cli/zally/domain"
)

func TestJSONOutput(t *testing.T) {
	const spec = "commands/testdata/minimal_swagger.json"
	tests := []struct {
		name       string
		args       []string
		method     string
		path       string
		query      string
		status     int
		response   string
		wantCode   int
		wantError  string
		wantOutput bool
	}{
		{
			name: "lint with no violations",
			args: []string{"lint", spec}, method: http.MethodPost, path: "/api-violations",
			status: http.StatusOK, response: `{"external_id":"review-123","violations":[],"violations_count":{"must":0},"message":"Review complete","future_field":{"value":42}}`,
			wantOutput: true,
		},
		{
			name: "lint with SHOULD violation",
			args: []string{"lint", spec}, method: http.MethodPost, path: "/api-violations",
			status: http.StatusOK, response: `{"violations":[{"title":"Suggested change","violation_type":"SHOULD","future_field":true}]}`,
			wantOutput: true,
		},
		{
			name: "lint with MUST violation preserves JSON and exit code",
			args: []string{"lint", spec}, method: http.MethodPost, path: "/api-violations",
			status: http.StatusOK, response: `{"violations":[{"title":"Required change","violation_type":"MUST","pointer":"/paths","start_line":10,"end_line":12}],"message":"Update available"}`,
			wantCode: domain.ValidationError, wantError: "1 'MUST' violation(s) found", wantOutput: true,
		},
		{
			name: "rules with type filter",
			args: []string{"rules", "--type", "must"}, method: http.MethodGet, path: "/supported-rules", query: "is_active=true&type=must",
			status: http.StatusOK, response: `{"rules":[{"title":"First rule","code":"001","type":"MUST","is_active":true,"future_field":"preserved"}]}`,
			wantOutput: true,
		},
		{
			name: "lint with HTTP failure",
			args: []string{"lint", spec}, method: http.MethodPost, path: "/api-violations",
			status: http.StatusBadRequest, response: `{"message":"Invalid specification"}`,
			wantCode: domain.ServerError, wantError: "HTTP Status: 400",
		},
		{
			name: "lint with malformed JSON",
			args: []string{"lint", spec}, method: http.MethodPost, path: "/api-violations",
			status: http.StatusOK, response: `{"violations":[]}` + " not JSON",
			wantCode: domain.ServerError, wantError: "invalid character",
		},
		{
			name: "rules with malformed JSON",
			args: []string{"rules"}, method: http.MethodGet, path: "/supported-rules", query: "is_active=true",
			status: http.StatusOK, response: `{"rules":`,
			wantCode: domain.ServerError, wantError: "unexpected end of JSON input",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tt.method || r.URL.Path != tt.path || r.URL.RawQuery != tt.query {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.response)
			}))
			defer server.Close()

			args := append([]string{"zally", "--linter-service", server.URL, "--format", "json"}, tt.args...)
			var stdout, stderr bytes.Buffer
			if code := run(args, &stdout, &stderr); code != tt.wantCode {
				t.Errorf("exit code = %d; want %d (stderr: %s)", code, tt.wantCode, stderr.String())
			}
			wantOutput := ""
			if tt.wantOutput {
				wantOutput = tt.response
			}
			if stdout.String() != wantOutput {
				t.Errorf("stdout = %q; want %q", stdout.String(), wantOutput)
			}
			if tt.wantError == "" {
				if stderr.Len() != 0 {
					t.Errorf("unexpected stderr: %q", stderr.String())
				}
			} else if !strings.Contains(stderr.String(), tt.wantError) {
				t.Errorf("stderr = %q; want substring %q", stderr.String(), tt.wantError)
			}
		})
	}
}

func TestJSONOutputMissingFile(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"zally", "--format=json", "lint"}, &stdout, &stderr)
	if code != domain.ClientError {
		t.Errorf("exit code = %d; want %d", code, domain.ClientError)
	}
	if stdout.Len() != 0 {
		t.Errorf("unexpected stdout: %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "Please specify Swagger File") {
		t.Errorf("unexpected stderr: %q", stderr.String())
	}
}
