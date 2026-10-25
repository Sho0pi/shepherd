package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	shepherd "github.com/sho0pi/shepherd"
	"github.com/sho0pi/shepherd/internal/config"
	"github.com/sho0pi/shepherd/internal/gh"
	"github.com/sho0pi/shepherd/internal/herdr"
	"github.com/sho0pi/shepherd/internal/rank"
	"github.com/sho0pi/shepherd/internal/tui"
)

var newCmd = &cobra.Command{
	Use:   "new",
	Short: "Pick issues and release the herd on the current repo",
	Args:  cobra.NoArgs,
	RunE:  func(*cobra.Command, []string) error { return runNew() },
}

func runNew() error {
	repo, err := checkPrereqs()
	if err != nil {
		return err
	}
	cfg := config.Load(repo)
	label := filepath.Base(repo) + "-shepherd"
	inside := os.Getenv("HERDR_ENV") == "1"

	c := &herdr.Client{}
	if inside {
		// re-run guard: workspace already herded -> just focus it
		if ws := c.FindWorkspace(label); ws != "" && c.HasAgent("shepherd") {
			fmt.Println("shepherd workspace already exists, focusing it.")
			return c.FocusWorkspace(ws)
		}
	} else {
		c = &herdr.Client{Session: label}
		if !c.Alive() {
			fmt.Println("booting herdr session:", label)
			if err := herdr.BootSession(label); err != nil {
				return err
			}
			// don't wait here - the picker time overlaps the boot
		}
	}

	fmt.Println(shepherd.Banner)

	// fetch + rank behind one spinner
	var issues []gh.Issue
	var easy []int
	err = tui.WithSpinner("Reading the flock...", func(ctx context.Context) error {
		if issues, err = gh.ListOpenIssues(repo); err != nil {
			return err
		}
		rctx, cancel := context.WithTimeout(ctx, 60*time.Second)
		defer cancel()
		easy = rank.EasyIssues(rctx, repo, issues, cfg.MaxIssues) // nil on failure = unranked
		return nil
	})
	if err != nil {
		return err
	}

	selected, custom, err := tui.PickIssues(issues, easy, cfg.MaxIssues)
	if err != nil {
		return err
	}
	if len(selected)+len(custom) == 0 {
		fmt.Println("nothing to herd.")
		return nil
	}

	if len(custom) > 0 {
		err = tui.WithSpinner("Filing new issues...", func(context.Context) error {
			for _, title := range custom {
				n, err := gh.CreateIssue(repo, title)
				if err != nil {
					return err
				}
				selected = append(selected, n)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	if err := prepareStateDir(repo); err != nil {
		return err
	}

	if !inside {
		if err := c.WaitReady(10 * time.Second); err != nil {
			return err
		}
		// resurrection guard: a stopped session boots with its old panes intact
		if c.HasAgent("shepherd") {
			fmt.Println("session already has a shepherd (resurrected run), attaching.")
			return herdr.Attach(label)
		}
	}

	if err := spawnHerd(c, repo, label, inside, cfg.MaxWorkers, selected); err != nil {
		return err
	}

	if inside {
		fmt.Println("shepherd released in workspace", label)
		return nil
	}
	return herdr.Attach(label)
}

func checkPrereqs() (repo string, err error) {
	for _, bin := range []string{"herdr", "claude", "gh", "git"} {
		if _, err := exec.LookPath(bin); err != nil {
			return "", fmt.Errorf("missing dependency: %s", bin)
		}
	}
	if exec.Command("gh", "auth", "status").Run() != nil {
		return "", fmt.Errorf("gh not authenticated (run: gh auth login)")
	}
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", fmt.Errorf("not inside a git repository")
	}
	herdr.InstallClaudeIntegration()
	return strings.TrimSpace(string(out)), nil
}

// prepareStateDir creates $repo/.shepherd/, git-excludes it, and extracts the
// embedded assets the orchestrator and banner pane read at runtime.
func prepareStateDir(repo string) error {
	base := filepath.Join(repo, ".shepherd")
	for _, d := range []string{"briefs", "status", "worktrees", "prompts"} {
		if err := os.MkdirAll(filepath.Join(base, d), 0o755); err != nil {
			return err
		}
	}
	exclude := filepath.Join(repo, ".git", "info", "exclude")
	if data, err := os.ReadFile(exclude); err != nil || !strings.Contains(string(data), ".shepherd/") {
		f, err := os.OpenFile(exclude, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			fmt.Fprintln(f, ".shepherd/")
			f.Close()
		}
	}
	if err := os.WriteFile(filepath.Join(base, "prompts", "worker-brief.md"), []byte(shepherd.WorkerBriefMD), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(base, "banner.txt"), []byte(shepherd.Banner), 0o644)
}

func spawnHerd(c *herdr.Client, repo, label string, inside bool, maxWorkers int, issues []int) error {
	nums := make([]string, len(issues))
	for i, n := range issues {
		nums[i] = fmt.Sprint(n)
	}
	kickoff := fmt.Sprintf(
		"CONFIG: REPO=%s PROMPTS=%s MAX_WORKERS=%d ISSUES=%s. Begin herding.",
		repo, filepath.Join(repo, ".shepherd", "prompts"), maxWorkers, strings.Join(nums, ","))

	shepherdArgv := []string{"claude", "--dangerously-skip-permissions",
		"--append-system-prompt", shepherd.ShepherdMD, kickoff}
	reviewerArgv := []string{"claude", "--dangerously-skip-permissions",
		"--append-system-prompt", shepherd.ReviewerMD,
		"Wait for review assignments from the shepherd."}

	var wsID string
	if inside {
		ws, rootPane, err := c.CreateWorkspace(repo, label)
		if err != nil {
			return err
		}
		wsID = ws
		defer c.ClosePane(rootPane)
	}

	shepPane, err := c.StartAgent("shepherd", repo, wsID, "", shepherdArgv)
	if err != nil {
		return err
	}

	// reviewer gets its own tab next to the shepherd's
	if tabID, rootPane, err := c.CreateTab("reviewer", repo, wsID); err == nil {
		if _, err := c.StartAgent("reviewer", repo, "", tabID, reviewerArgv); err == nil {
			c.ClosePane(rootPane)
		}
	}

	// banner pane: redraw loop because panes are 80x24 while headless
	if bannerPane, err := c.SplitPane(shepPane, "right", 0.72, repo); err == nil {
		_ = c.PaneRun(bannerPane, fmt.Sprintf(
			"while :; do clear; cat '%s'; sleep 5; done",
			filepath.Join(repo, ".shepherd", "banner.txt")))
	}
	return nil
}
