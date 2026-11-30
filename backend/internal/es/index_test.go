package es

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"natsusaka-search/internal/config"
)

func TestPublishAcceptsMissingOldAliasOnFirstImport(t *testing.T) {
	tests := []struct {
		name   string
		reply  string
		wantOK bool
	}{
		{"first import", `{"acknowledged":true,"errors":true,"action_results":[{"status":404,"error":{"type":"aliases_not_found_exception"}},{"status":200}]}`, true},
		{"replacement", `{"acknowledged":true,"errors":false}`, true},
		{"failed addition", `{"acknowledged":true,"errors":true,"action_results":[{"status":404,"error":{"type":"aliases_not_found_exception"}},{"status":400}]}`, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/stage/_refresh":
					w.WriteHeader(http.StatusOK)
				case "/_aliases":
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(tc.reply))
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			err := New(config.Elasticsearch{URL: server.URL}, config.Search{}).
				Publish(context.Background(), "stage", "stage-alias")
			if (err == nil) != tc.wantOK {
				t.Fatalf("got %v, want success %t", err, tc.wantOK)
			}
		})
	}
}
