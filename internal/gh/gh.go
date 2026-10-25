// Package gh wraps the GitHub CLI. All GitHub access goes through the
// gh binary so shepherd needs no tokens or API client of its own.
package gh

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type Issue struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

func ListOpenIssues(repo string) ([]Issue, error) {
	cmd := exec.Command("gh", "issue", "list", "--state", "open",
		"--json", "number,title,body", "--limit", "50")
	cmd.Dir = repo
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh issue list: %w", err)
	}
	var issues []Issue
	if err := json.Unmarshal(out, &issues); err != nil {
		return nil, fmt.Errorf("parse gh issue list: %w", err)
	}
	return issues, nil
}

// CreateIssue files a new issue and returns its number (parsed from the URL gh prints).
func CreateIssue(repo, title string) (int, error) {
	cmd := exec.Command("gh", "issue", "create", "--title", title,
		"--body", "Created by shepherd from the launch picker.")
	cmd.Dir = repo
	out, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("gh issue create %q: %w", title, err)
	}
	url := strings.TrimSpace(string(out))
	n, err := strconv.Atoi(url[strings.LastIndex(url, "/")+1:])
	if err != nil {
		return 0, fmt.Errorf("parse issue number from %q: %w", url, err)
	}
	return n, nil
}
