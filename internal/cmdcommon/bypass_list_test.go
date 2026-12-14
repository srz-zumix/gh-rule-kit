package cmdcommon

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/cli/go-gh/v2/pkg/repository"
)

type testBypassListScope struct {
	BypassListScope
	repo repository.Repository
}

func (s testBypassListScope) Parse() (repository.Repository, error) { return s.repo, nil }

func TestBypassListCommandRequestsAndJSON(t *testing.T) {
	tests := []struct {
		name     string
		scope    BypassListScope
		repo     repository.Repository
		args     []string
		path     string
		extraKey string
		extraVal string
	}{
		{"repository", NewRepoScope(), repository.Repository{Owner: "acme", Name: "app"}, nil, "/repos/acme/app/bypass-requests/push-rules", "", ""},
		{"organization", NewOrgScope(), repository.Repository{Owner: "acme"}, []string{"--repository-name", "app"}, "/orgs/acme/bypass-requests/push-rules", "repository_name", "app"},
		{"enterprise", NewEnterpriseScope(), repository.Repository{Owner: "ent"}, []string{"--enterprise", "ent", "--organization-name", "acme"}, "/enterprises/ent/bypass-requests/push-rules", "organization_name", "acme"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests := []string{}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests = append(requests, r.URL.Path)
				if r.URL.Path != tt.path {
					http.NotFound(w, r)
					return
				}
				q := r.URL.Query()
				want := map[string]string{
					"reviewer":       "alice",
					"requester":      "bob",
					"time_period":    "week",
					"request_status": "completed",
				}
				for _, k := range []string{"repository_name", "organization_name"} {
					want[k] = ""
				}
				if tt.extraKey != "" {
					want[tt.extraKey] = tt.extraVal
				}
				for k, v := range want {
					if got := q.Get(k); got != v {
						t.Errorf("query %s = %q, want %q (%s)", k, got, v, r.URL)
					}
				}
				_, _ = fmt.Fprint(w, `[{"id":1,"number":42,"status":"completed","requester":{"login":"bob"}}]`)
			}))
			defer server.Close()
			t.Setenv("GH_HOST", "github.com")
			t.Setenv("GH_TOKEN", "test-token")
			t.Setenv("GITHUB_API_URL", server.URL)

			cmd := NewBypassListCmd(testBypassListScope{BypassListScope: tt.scope, repo: tt.repo})
			args := append([]string{"--reviewer", "alice", "--requester", "bob", "--time-period", "week", "--status", "completed", "--format", "json"}, tt.args...)
			cmd.SetArgs(args)
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			oldStdout := os.Stdout
			os.Stdout = writer
			err = cmd.Execute()
			os.Stdout = oldStdout
			_ = writer.Close()
			output, readErr := io.ReadAll(reader)
			_ = reader.Close()
			if err != nil || readErr != nil {
				t.Fatalf("command error = %v, read error = %v", err, readErr)
			}
			if len(requests) != 1 || requests[0] != tt.path {
				t.Fatalf("unexpected requests: %v", requests)
			}
			var data []map[string]any
			if err := json.Unmarshal(output, &data); err != nil || len(data) != 1 {
				t.Fatalf("unexpected JSON output %q: %v", output, err)
			}
			if data[0]["number"] != float64(42) || data[0]["status"] != "completed" {
				t.Fatalf("unexpected JSON content: %s", output)
			}
		})
	}
}
