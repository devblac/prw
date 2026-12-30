//go:build integration

// Integration tests against the real GitHub API. They are excluded from the normal
// `go test ./...` run and executed nightly by .github/workflows/integration.yml, or
// locally with `make integration`.
//
// They exist because unit tests with mocked responses can't catch a wrong assumption
// about the API itself: the original prw only read /commits/{sha}/status, which never
// reports GitHub Actions results, and every mocked test still passed.
//
// The merged PR used as a fixture never changes. Check runs do expire, though: GitHub
// deletes them after the repository's retention period (at most 90 days for public
// repos), so the tests that need them look up a recent commit at run time instead of
// pinning a SHA; see actionsOnlyCommit. GITHUB_TOKEN is used when set (CI provides one);
// otherwise the requests are unauthenticated, which works for public repos.
package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sync"
	"testing"
	"time"
)

const (
	fixtureOwner = "devblac"
	fixtureRepo  = "prw"

	// A merged pull request.
	fixtureMergedPR = 5
)

func integrationClient(t *testing.T) *Client {
	t.Helper()
	return NewClient(os.Getenv("GITHUB_TOKEN"))
}

// rawGet decodes an API response without going through Client, so that picking the
// fixture and knowing its expected result don't depend on the code under test.
func rawGet(path string, v any) error {
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com"+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", path, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// actionsCommit is a commit whose CI ran only on GitHub Actions and passed: /status
// reports "pending" with zero statuses, while /check-runs has checkRuns successful runs.
type actionsCommit struct {
	sha       string
	checkRuns int
}

// findActionsOnlyCommit returns the newest pull request head that is an actionsCommit.
// It doesn't look at main, whose head also carries the nightly run of these very tests.
// The search runs once per test binary to spare the unauthenticated rate limit.
var findActionsOnlyCommit = sync.OnceValues(func() (actionsCommit, error) {
	repo := fmt.Sprintf("/repos/%s/%s", fixtureOwner, fixtureRepo)

	var prs []struct {
		Head struct {
			SHA string `json:"sha"`
		} `json:"head"`
	}
	if err := rawGet(repo+"/pulls?state=all&sort=created&direction=desc&per_page=20", &prs); err != nil {
		return actionsCommit{}, err
	}

	for _, pr := range prs {
		var checks struct {
			TotalCount int `json:"total_count"`
			CheckRuns  []struct {
				Conclusion string `json:"conclusion"` // null until completed
				App        struct {
					Slug string `json:"slug"`
				} `json:"app"`
			} `json:"check_runs"`
		}
		if err := rawGet(repo+"/commits/"+pr.Head.SHA+"/check-runs?per_page=100", &checks); err != nil {
			return actionsCommit{}, err
		}
		passed := 0
		for _, run := range checks.CheckRuns {
			if run.App.Slug == "github-actions" && run.Conclusion == "success" {
				passed++
			}
		}
		if passed == 0 || passed != checks.TotalCount {
			continue // expired, still running, failed, or not only Actions
		}

		var status struct {
			TotalCount int `json:"total_count"`
		}
		if err := rawGet(repo+"/commits/"+pr.Head.SHA+"/status", &status); err != nil {
			return actionsCommit{}, err
		}
		if status.TotalCount == 0 {
			return actionsCommit{sha: pr.Head.SHA, checkRuns: passed}, nil
		}
	}
	return actionsCommit{}, fmt.Errorf("none of the last %d pull requests has a head commit with only successful GitHub Actions check runs; "+
		"GitHub deletes check runs after at most 90 days, so if the repository has been quiet, any new pull request with passing CI fixes this", len(prs))
})

func actionsOnlyCommit(t *testing.T) actionsCommit {
	t.Helper()
	commit, err := findActionsOnlyCommit()
	if err != nil {
		t.Fatalf("finding a commit to test against: %v", err)
	}
	t.Logf("using commit %s (%d check runs)", commit.sha, commit.checkRuns)
	return commit
}

func TestIntegration_ActionsOnlyCommitResolvesToSuccess(t *testing.T) {
	c := integrationClient(t)
	commit := actionsOnlyCommit(t)

	status, err := c.GetCombinedStatus(context.Background(), fixtureOwner, fixtureRepo, commit.sha)
	if err != nil {
		t.Fatalf("GetCombinedStatus: %v", err)
	}
	// Documents the API behavior prw has to work around.
	if NormalizeState(status.State) != "pending" || status.TotalCount != 0 {
		t.Logf("note: legacy status changed to state=%q total_count=%d", status.State, status.TotalCount)
	}

	runs, err := c.GetCheckRuns(context.Background(), fixtureOwner, fixtureRepo, commit.sha)
	if err != nil {
		t.Fatalf("GetCheckRuns: %v", err)
	}
	if len(runs) != commit.checkRuns {
		t.Fatalf("got %d check runs for an Actions-only commit, want %d", len(runs), commit.checkRuns)
	}

	ci := SummarizeCI(status, runs)
	if ci.State != "success" {
		t.Errorf("aggregated state = %q, want success (legacy=%q/%d, %d check runs, failed=%v)",
			ci.State, status.State, status.TotalCount, len(runs), ci.FailedChecks)
	}
}

func TestIntegration_FetchCIStatus(t *testing.T) {
	commit := actionsOnlyCommit(t)
	ci, err := FetchCIStatus(context.Background(), integrationClient(t), fixtureOwner, fixtureRepo, commit.sha)
	if err != nil {
		t.Fatalf("FetchCIStatus: %v", err)
	}
	if ci.State != "success" {
		t.Errorf("state = %q, want success", ci.State)
	}
	if len(ci.FailedChecks) != 0 {
		t.Errorf("expected no failed checks, got %v", ci.FailedChecks)
	}
}

func TestIntegration_MergedPullRequest(t *testing.T) {
	pr, err := integrationClient(t).GetPullRequest(context.Background(), fixtureOwner, fixtureRepo, fixtureMergedPR)
	if err != nil {
		t.Fatalf("GetPullRequest: %v", err)
	}
	if pr.Number != fixtureMergedPR {
		t.Errorf("number = %d, want %d", pr.Number, fixtureMergedPR)
	}
	if !pr.IsClosed() || !pr.Merged {
		t.Errorf("expected PR #%d to be closed and merged, got state=%q merged=%v", fixtureMergedPR, pr.State, pr.Merged)
	}
	if pr.Title == "" || pr.Head.SHA == "" {
		t.Errorf("expected title and head SHA to be populated, got %+v", pr)
	}
}

// statusRecorder records the HTTP status of every response.
type statusRecorder struct {
	codes []int
}

func (s *statusRecorder) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err == nil {
		s.codes = append(s.codes, resp.StatusCode)
	}
	return resp, err
}

func TestIntegration_ConditionalRequestsAreFree(t *testing.T) {
	if os.Getenv("GITHUB_TOKEN") == "" {
		// Unauthenticated 304s still count against the 60/h limit; GitHub only
		// exempts them for authenticated requests.
		t.Skip("needs GITHUB_TOKEN")
	}
	c := integrationClient(t)
	rec := &statusRecorder{}
	c.HTTPClient.Transport = rec

	first, err := c.GetPullRequest(context.Background(), fixtureOwner, fixtureRepo, fixtureMergedPR)
	if err != nil {
		t.Fatalf("first request: %v", err)
	}
	before := c.RateLimit()

	second, err := c.GetPullRequest(context.Background(), fixtureOwner, fixtureRepo, fixtureMergedPR)
	if err != nil {
		t.Fatalf("second request: %v", err)
	}
	after := c.RateLimit()

	if len(rec.codes) != 2 || rec.codes[0] != http.StatusOK || rec.codes[1] != http.StatusNotModified {
		t.Fatalf("status codes = %v, want [200 304]", rec.codes)
	}
	if second.Title != first.Title || second.Head.SHA != first.Head.SHA {
		t.Errorf("cached body differs: %+v vs %+v", second, first)
	}
	if !before.Known || !after.Known {
		t.Fatalf("rate limit headers missing: %+v / %+v", before, after)
	}
	// Other clients sharing the token may spend quota concurrently, so only require
	// that this 304 didn't cost anything when the window didn't roll over.
	if after.Reset.Equal(before.Reset) && after.Remaining < before.Remaining {
		t.Errorf("304 consumed quota: remaining %d -> %d", before.Remaining, after.Remaining)
	}
	t.Logf("rate limit: %d/%d remaining (unchanged by the 304)", after.Remaining, after.Limit)
}

func TestIntegration_MissingPullRequestIs404(t *testing.T) {
	_, err := integrationClient(t).GetPullRequest(context.Background(), fixtureOwner, fixtureRepo, 999999)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("expected a 404 APIError, got %v", err)
	}
}
