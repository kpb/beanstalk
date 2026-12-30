package releases

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestCheck(t *testing.T) {
	for _, test := range []struct {
		name, installed, body, want string
	}{
		{"newer", "0.9.0", `{"tag_name":"v0.10.0"}`, "v0.10.0"},
		{"equal", "0.10.0", `{"tag_name":"v0.10.0"}`, ""},
		{"older", "0.10.1", `{"tag_name":"v0.10.0"}`, ""},
		{"development", "0.0.0-dev", `{"tag_name":"v0.10.0"}`, ""},
		{"prerelease flag", "0.9.0", `{"tag_name":"v0.10.0","prerelease":true}`, ""},
		{"draft flag", "0.9.0", `{"tag_name":"v0.10.0","draft":true}`, ""},
		{"prerelease tag", "0.9.0", `{"tag_name":"v0.10.0-rc.1"}`, ""},
		{"bad response", "0.9.0", `not JSON`, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			var attempts atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				attempts.Add(1)
				fmt.Fprint(w, test.body)
			}))
			defer server.Close()

			got := check(t.Context(), test.installed, t.TempDir(), server.URL, server.Client())
			if got != test.want {
				t.Errorf("check = %q, want %q", got, test.want)
			}
			if test.name == "development" && attempts.Load() != 0 {
				t.Error("development build made a request")
			}
		})
	}
}

func TestCheckThrottlesFailedRequestsUntilAttemptExpires(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, `{"tag_name":"v0.10.0"}`)
	}))
	defer server.Close()
	cache := t.TempDir()
	checkRelease := func() string {
		return check(t.Context(), "0.9.0", cache, server.URL, server.Client())
	}

	if got := checkRelease(); got != "" {
		t.Fatalf("failed check returned %q", got)
	}
	if got := checkRelease(); got != "" || attempts.Load() != 1 {
		t.Fatalf("throttled check returned %q after %d requests", got, attempts.Load())
	}
	expired := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(filepath.Join(cache, "release-check"), expired, expired); err != nil {
		t.Fatal(err)
	}
	if got := checkRelease(); got != "v0.10.0" || attempts.Load() != 2 {
		t.Fatalf("expired check returned %q after %d requests", got, attempts.Load())
	}
}
