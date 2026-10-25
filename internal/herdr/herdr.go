// Package herdr wraps the herdr CLI. Everything is exec-based; a Client
// with an empty Session targets the socket from the environment (i.e. we
// are inside a herdr pane), otherwise --session is passed on every call.
package herdr

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

type Client struct {
	Session string // "" = current session via env socket
}

func (c *Client) args(sub ...string) []string {
	if c.Session == "" {
		return sub
	}
	return append([]string{"--session", c.Session}, sub...)
}

func (c *Client) run(sub ...string) ([]byte, error) {
	out, err := exec.Command("herdr", c.args(sub...)...).Output()
	if err != nil {
		return nil, fmt.Errorf("herdr %v: %w", sub, err)
	}
	return out, nil
}

// resultJSON runs a herdr command and unmarshals the "result" envelope field into out.
func (c *Client) resultJSON(out any, sub ...string) error {
	raw, err := c.run(sub...)
	if err != nil {
		return err
	}
	var envelope struct {
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return fmt.Errorf("herdr %v: bad json: %w", sub, err)
	}
	return json.Unmarshal(envelope.Result, out)
}

type Agent struct {
	Name        string `json:"name"`
	AgentStatus string `json:"agent_status"`
	PaneID      string `json:"pane_id"`
	WorkspaceID string `json:"workspace_id"`
}

type pane struct {
	PaneID string `json:"pane_id"`
}

// Alive reports whether the session socket answers.
func (c *Client) Alive() bool {
	return exec.Command("herdr", c.args("agent", "list")...).Run() == nil
}

// BootSession starts a detached headless server for the named session.
func BootSession(session string) error {
	cmd := exec.Command("herdr", "server", "--session", session)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("boot herdr session %s: %w", session, err)
	}
	return cmd.Process.Release()
}

// WaitReady polls until the session socket answers.
func (c *Client) WaitReady(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if c.Alive() {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("herdr session %q not ready after %s", c.Session, timeout)
}

func (c *Client) Agents() ([]Agent, error) {
	var res struct {
		Agents []Agent `json:"agents"`
	}
	err := c.resultJSON(&res, "agent", "list")
	return res.Agents, err
}

func (c *Client) HasAgent(name string) bool {
	agents, err := c.Agents()
	if err != nil {
		return false
	}
	for _, a := range agents {
		if a.Name == name {
			return true
		}
	}
	return false
}

// FindWorkspace returns the workspace id with the given label, or "".
func (c *Client) FindWorkspace(label string) string {
	var res struct {
		Workspaces []struct {
			WorkspaceID string `json:"workspace_id"`
			Label       string `json:"label"`
		} `json:"workspaces"`
	}
	if c.resultJSON(&res, "workspace", "list") != nil {
		return ""
	}
	for _, w := range res.Workspaces {
		if w.Label == label {
			return w.WorkspaceID
		}
	}
	return ""
}

// CreateWorkspace makes a focused workspace and returns its id and root pane id.
func (c *Client) CreateWorkspace(cwd, label string) (wsID, rootPane string, err error) {
	var res struct {
		Workspace struct {
			WorkspaceID string `json:"workspace_id"`
		} `json:"workspace"`
		RootPane pane `json:"root_pane"`
	}
	err = c.resultJSON(&res, "workspace", "create", "--cwd", cwd, "--label", label, "--focus")
	return res.Workspace.WorkspaceID, res.RootPane.PaneID, err
}

func (c *Client) FocusWorkspace(id string) error {
	_, err := c.run("workspace", "focus", id)
	return err
}

// CreateTab makes a labeled tab and returns its id and root pane id.
// workspaceID may be empty (herdr picks the current/only workspace).
func (c *Client) CreateTab(label, cwd, workspaceID string) (tabID, rootPane string, err error) {
	args := []string{"tab", "create", "--label", label, "--cwd", cwd, "--no-focus"}
	if workspaceID != "" {
		args = append(args, "--workspace", workspaceID)
	}
	var res struct {
		Tab struct {
			TabID string `json:"tab_id"`
		} `json:"tab"`
		RootPane pane `json:"root_pane"`
	}
	err = c.resultJSON(&res, args...)
	return res.Tab.TabID, res.RootPane.PaneID, err
}

// StartAgent spawns an agent process. Exactly one of workspaceID/tabID may be
// set to place it; both empty places it in the current tab.
func (c *Client) StartAgent(name, cwd, workspaceID, tabID string, argv []string) (paneID string, err error) {
	args := []string{"agent", "start", name, "--cwd", cwd, "--no-focus"}
	if workspaceID != "" {
		args = append(args, "--workspace", workspaceID)
	}
	if tabID != "" {
		args = append(args, "--tab", tabID)
	}
	args = append(args, "--")
	args = append(args, argv...)
	var res struct {
		Agent Agent `json:"agent"`
	}
	err = c.resultJSON(&res, args...)
	return res.Agent.PaneID, err
}

func (c *Client) ClosePane(id string) {
	_, _ = c.run("pane", "close", id)
}

// SplitPane splits and returns the new pane id.
func (c *Client) SplitPane(paneID, direction string, ratio float64, cwd string) (string, error) {
	var res struct {
		Pane pane `json:"pane"`
	}
	err := c.resultJSON(&res, "pane", "split", paneID,
		"--direction", direction, "--ratio", fmt.Sprintf("%.2f", ratio),
		"--cwd", cwd, "--no-focus")
	return res.Pane.PaneID, err
}

// PaneRun types a command into a pane and submits it.
func (c *Client) PaneRun(paneID, command string) error {
	_, err := c.run("pane", "run", paneID, command)
	return err
}

// Attach replaces the current process with `herdr session attach`.
func Attach(session string) error {
	path, err := exec.LookPath("herdr")
	if err != nil {
		return err
	}
	return syscall.Exec(path, []string{"herdr", "session", "attach", session}, os.Environ())
}

// InstallClaudeIntegration is idempotent; needed for authoritative agent state.
func InstallClaudeIntegration() {
	_ = exec.Command("herdr", "integration", "install", "claude").Run()
}
