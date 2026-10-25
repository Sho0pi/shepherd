<p align="center">
  <img src="assets/logo.png" alt="Shepherd" width="160">
</p>

<h1 align="center">Shepherd</h1>

<p align="center">A multi-agent GitHub issue orchestrator. Agents are just workers in your company.</p>

## What it does

Shepherd reads your repo's open GitHub issues and herds a fleet of coding agents through them.
You pick the issues in an interactive launcher (with easy wins pre-suggested), and can add ad-hoc tasks on the spot.
Each selected issue gets its own worker: a Claude Code agent in its own [herdr](https://herdr.dev) tab and its own git worktree.
Workers solve the issue, test locally, and open a documented pull request.
A reviewer agent posts a verdict score on every PR.
You stay the boss: you answer workers' questions and you approve the merges.
Merged issues unblock their dependents, and the herd continues until your selection is done.

## Requirements

- [herdr](https://herdr.dev)
- [Claude Code](https://claude.com/claude-code) (`claude`)
- [GitHub CLI](https://cli.github.com) (`gh`, authenticated)

## Install

```bash
brew install sho0pi/tap/shepherd
```

or:

```bash
curl -fsSL https://raw.githubusercontent.com/sho0pi/shepherd/master/install.sh | sh
```

or with Go:

```bash
go install github.com/sho0pi/shepherd/cmd/shepherd@latest
```

## Usage

```bash
cd your-project
shepherd new
```

This boots a herdr session named `<repo>-shepherd`, shows your open issues (cheapest wins pre-checked), lets you multi-select and add custom tasks (each becomes a real GitHub issue), then releases the herd and attaches you to the session.

Issues whose body contains a line like `Blocked by #1, #2` wait until those issues are closed.

### Configuration

Optional `.shepherd/config` in the target repo (environment variables win):

```bash
MAX_WORKERS=2   # concurrent worker agents
MAX_ISSUES=5    # pre-checked suggestions in the picker
```

### Try it

```bash
scripts/demo-setup.sh   # creates a private demo repo with 3 issues
cd shepherd-demo
shepherd new
```

## Status

Early work in progress.

## License

[Apache License 2.0](LICENSE).
