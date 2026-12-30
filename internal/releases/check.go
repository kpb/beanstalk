// Package releases checks for newer published Beanstalk releases.
package releases

import (
	"context"
	"encoding/json"
	goversion "go/version"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/gofrs/flock"
)

const (
	latestURL     = "https://api.github.com/repos/kpb/beanstalk/releases/latest"
	checkInterval = 24 * time.Hour
)

// UpgradeURL documents the upgrade paths for supported installation methods.
const UpgradeURL = "https://github.com/kpb/beanstalk#upgrade"

var stableVersion = regexp.MustCompile(`^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// Check returns the tag of a newer stable release, or an empty string if no
// notice should be shown. Call it in the background.
func Check(ctx context.Context, installed string) string {
	if !stableVersion.MatchString(installed) {
		return ""
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	client := &http.Client{Timeout: 2 * time.Second}
	return check(ctx, installed, filepath.Join(cache, "beanstalk"), latestURL, client)
}

func check(ctx context.Context, installed, cache, endpoint string, client *http.Client) string {
	if !stableVersion.MatchString(installed) || ctx.Err() != nil || !recordAttempt(cache) {
		return ""
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return ""
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := client.Do(request)
	if err != nil {
		return ""
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return ""
	}
	var release struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&release); err != nil {
		return ""
	}
	if release.Draft || release.Prerelease || !stableVersion.MatchString(release.Tag) {
		return ""
	}
	if goversion.Compare("go"+strings.TrimPrefix(release.Tag, "v"), "go"+strings.TrimPrefix(installed, "v")) <= 0 {
		return ""
	}
	return release.Tag
}

func recordAttempt(cache string) bool {
	if err := os.MkdirAll(cache, 0o700); err != nil {
		return false
	}
	path := filepath.Join(cache, "release-check")
	lock := flock.New(path + ".lock")
	locked, err := lock.TryLock()
	if err != nil || !locked {
		return false
	}
	defer lock.Close()
	info, err := os.Stat(path)
	if err == nil && time.Since(info.ModTime()) < checkInterval {
		return false
	}
	if err != nil && !os.IsNotExist(err) {
		return false
	}
	// Persist the attempt before the request so failures are throttled too.
	return os.WriteFile(path, []byte("last release check\n"), 0o600) == nil
}
