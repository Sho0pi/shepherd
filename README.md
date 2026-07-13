<p align="center">
  <img src="assets/logo.png" alt="Shepherd" width="160">
</p>

<h1 align="center">Shepherd</h1>

<p align="center">A multi-agent GitHub issue orchestrator. Agents are just workers in your company.</p>

## What it does

Shepherd reads your repo's open GitHub issues and herds a fleet of coding agents through them.
Each issue gets its own worker: a Claude Code agent in its own [herdr](https://herdr.dev) pane and its own git worktree.
Workers solve the issue, test locally, and open a documented pull request.
A reviewer agent posts a verdict score on every PR.
You stay the boss: you answer workers' questions and you approve the merges.
Merged issues unblock their dependents, and the loop continues until the backlog is dry.

## Requirements

- [herdr](https://herdr.dev)
- [Claude Code](https://claude.com/claude-code) (`claude`)
- [GitHub CLI](https://cli.github.com) (`gh`, authenticated)

## Install

```bash
git clone https://github.com/sho0pi/shepherd
ln -s "$PWD/shepherd/bin/shepherd" ~/.local/bin/shepherd
```

## Usage

```bash
cd your-project
shepherd new
```

This creates (or joins) a herdr session named `<repo>-shepherd` with the shepherd orchestrator in a pane.
The shepherd triages issues, spawns workers, and tells you when it needs you.

Issues whose body contains a line like `Blocked by #1, #2` wait until those issues are closed.

### Configuration

Optional `.shepherd/config` in the target repo (environment variables win):

```bash
MAX_WORKERS=2   # concurrent worker agents
MAX_ISSUES=5    # issues per run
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
