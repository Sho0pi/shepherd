// Package rank asks a headless claude call to pick the cheapest issues.
package rank

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/sho0pi/shepherd/internal/gh"
)

const promptHeader = `You rank GitHub issues by how cheap and easy they are for an autonomous AI coding agent to finish (small diff, clear spec, low risk).

Issues:
`

// EasyIssues returns up to max issue numbers ranked easiest-first,
// or nil on any failure (timeout, parse error, unknown numbers) —
// the caller shows an unranked list in that case.
func EasyIssues(ctx context.Context, repo string, issues []gh.Issue, max int) []int {
	if len(issues) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteString(promptHeader)
	for _, is := range issues {
		body := is.Body
		if len(body) > 400 {
			body = body[:400]
		}
		fmt.Fprintf(&b, "#%d %s - %s\n", is.Number, is.Title, strings.ReplaceAll(body, "\n", " "))
	}
	fmt.Fprintf(&b, "\nReply with ONLY a JSON array of up to %d issue numbers that are the easiest wins, easiest first. No prose, no markdown fences. Example: [3,12]\n", max)

	cmd := exec.CommandContext(ctx, "claude", "-p", b.String(),
		"--model", "haiku", "--output-format", "json")
	cmd.Dir = repo
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	var envelope struct {
		IsError bool   `json:"is_error"`
		Result  string `json:"result"`
	}
	if json.Unmarshal(out, &envelope) != nil || envelope.IsError {
		return nil
	}
	text := strings.TrimSpace(envelope.Result)
	text = strings.TrimPrefix(text, "```json")
	text = strings.Trim(text, "` \n")
	var nums []int
	if json.Unmarshal([]byte(text), &nums) != nil {
		return nil
	}
	known := make(map[int]bool, len(issues))
	for _, is := range issues {
		known[is.Number] = true
	}
	var valid []int
	for _, n := range nums {
		if known[n] && len(valid) < max {
			valid = append(valid, n)
		}
	}
	return valid
}
