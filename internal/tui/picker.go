// Package tui is the interactive launch picker.
package tui

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/huh/spinner"

	"github.com/sho0pi/shepherd/internal/gh"
)

// PickIssues shows the multi-select of open issues (easy picks pre-checked)
// plus a free-text field for custom tasks (one per line). Returns the selected
// issue numbers and the custom task titles.
func PickIssues(issues []gh.Issue, easy []int, maxIssues int) (selected []int, custom []string, err error) {
	opts := make([]huh.Option[int], 0, len(issues))
	for _, is := range issues {
		label := fmt.Sprintf("#%-4d %s", is.Number, is.Title)
		if slices.Contains(easy, is.Number) {
			label += "  · easy pick"
		}
		opts = append(opts, huh.NewOption(label, is.Number).Selected(slices.Contains(easy, is.Number)))
	}

	var raw string
	fields := []huh.Field{}
	if len(opts) > 0 {
		fields = append(fields, huh.NewMultiSelect[int]().
			Title("Which issues should the herd work?").
			Options(opts...).
			Value(&selected))
	}
	fields = append(fields, huh.NewText().
		Title("Extra tasks - one per line (optional, each becomes a GitHub issue)").
		CharLimit(2000).
		Value(&raw))

	if err := huh.NewForm(huh.NewGroup(fields...)).Run(); err != nil {
		return nil, nil, err
	}

	for _, line := range strings.Split(raw, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			custom = append(custom, line)
		}
	}
	return selected, custom, nil
}

// WithSpinner runs fn behind a spinner with the given title.
func WithSpinner(title string, fn func(ctx context.Context) error) error {
	return spinner.New().Title(title).ActionWithErr(fn).Run()
}
