#!/usr/bin/env bash
# Format the repository Markdown with Prettier.
#
#   ./scripts/format-docs.sh           rewrite Markdown in place
#   ./scripts/format-docs.sh --check   exit 1 if any file would change
#
# CHANGELOG.md is owned by flatlog and excluded through .prettierignore.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

# Pinned so local runs, agents and CI all format identically.
prettier_version="3.10.3"

usage() {
    cat <<'EOF'
usage: scripts/format-docs.sh [--check]

  --check  exit 1 when a Markdown file is not Prettier-formatted
EOF
}

check=false
for arg in "$@"; do
    case "$arg" in
        --check) check=true ;;
        -h | --help)
            usage
            exit 0
            ;;
        *)
            printf 'unknown argument: %s\n\n' "$arg" >&2
            usage >&2
            exit 2
            ;;
    esac
done

if ! command -v npx >/dev/null 2>&1; then
    printf 'error: npx not found; install Node.js and pnpm\n' >&2
    exit 1
fi

if $check; then
    npx --yes "prettier@$prettier_version" --check "**/*.md"
else
    npx --yes "prettier@$prettier_version" --write "**/*.md"
fi
