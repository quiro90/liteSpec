// Package release looks for newer LiteSpec versions on GitHub.
package release

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const page = "https://github.com/quiro90/liteSpec/releases"

// URL is the public page where a version can be downloaded.
func URL(version string) string {
	return page + "/tag/" + version
}

// Latest returns the latest published version, without pre-releases.
func Latest(ctx context.Context) (string, error) {
	return latest(ctx, page)
}

// latest reads the tag from the redirect of the "latest release" link, so it
// needs neither a token nor the rate-limited GitHub API.
func latest(ctx context.Context, page string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodHead, page+"/latest", nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("User-Agent", "litespec")
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	_, version, _ := strings.Cut(response.Header.Get("Location"), "/releases/tag/")
	if _, ok := parse(version); !ok {
		return "", fmt.Errorf("no published version found (%s)", response.Status)
	}
	return version, nil
}

// Newer reports whether candidate is a later version than current. Versions
// that do not look like vX.Y.Z or vX.Y.Z-suffix are never newer nor older.
func Newer(candidate, current string) bool {
	a, okA := parse(candidate)
	b, okB := parse(current)
	if !okA || !okB {
		return false
	}
	for i := range a.numbers {
		if a.numbers[i] != b.numbers[i] {
			return a.numbers[i] > b.numbers[i]
		}
	}
	return b.preview && !a.preview
}

type semver struct {
	numbers [3]int
	preview bool
}

func parse(version string) (semver, bool) {
	var parsed semver
	rest, ok := strings.CutPrefix(version, "v")
	if !ok {
		return parsed, false
	}
	rest, suffix, preview := strings.Cut(rest, "-")
	parts := strings.Split(rest, ".")
	if len(parts) != len(parsed.numbers) || strings.ContainsFunc(suffix, notInSuffix) {
		return parsed, false
	}
	for i, part := range parts {
		value, err := strconv.ParseUint(part, 10, 31)
		if err != nil {
			return parsed, false
		}
		parsed.numbers[i] = int(value)
	}
	parsed.preview = preview
	return parsed, true
}

// notInSuffix keeps anything but plain tag characters off the terminal.
func notInSuffix(r rune) bool {
	return !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '.' || r == '-')
}
