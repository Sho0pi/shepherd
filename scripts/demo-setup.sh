#!/usr/bin/env bash
# demo-setup.sh - create the private MVP test repo with 3 issues (INTRO.md scenario)
# usage: scripts/demo-setup.sh [repo-name]   (clones into ./<repo-name>)
set -euo pipefail

NAME="${1:-shepherd-demo}"
DIR="$PWD/$NAME"

command -v gh >/dev/null || { echo "demo-setup: gh is required" >&2; exit 1; }
gh auth status >/dev/null 2>&1 || { echo "demo-setup: run gh auth login first" >&2; exit 1; }
[ -e "$DIR" ] && { echo "demo-setup: $DIR already exists" >&2; exit 1; }

mkdir -p "$DIR"
cd "$DIR"
git init -b main

# seed just enough python for issue 2's CI to have something to test
cat > main.py <<'EOF'
def greet(name: str) -> str:
    return f"hello, {name}"
EOF
cat > test_main.py <<'EOF'
from main import greet


def test_greet():
    assert greet("shepherd") == "hello, shepherd"
EOF

git add .
git commit -m "seed demo project"
gh repo create "$NAME" --private --source . --push

gh issue create --title "Create a simple README" --body \
"The repo has no README. Add a short README.md: project name, one-line description, how to run the tests."

gh issue create --title "Add CI for python testing" --body \
"Add a GitHub Actions workflow that runs the python tests with pytest on every push and pull request.
Ask the user which python version to target before implementing. Do not guess."

gh issue create --title "Add CI badge to README" --body \
"Add the CI workflow status badge to the top of README.md.

Blocked by #1, #2"

echo
echo "demo repo ready: $(gh repo view --json url -q .url)"
echo "next: cd $NAME && shepherd new"
