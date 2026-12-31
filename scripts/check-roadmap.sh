#!/bin/sh
# Passes when a change updates ROADMAP.md, or a commit message has a line "Roadmap: none - <reason>".
# Usage: scripts/check-roadmap.sh <base> [<head>]
set -eu
base=$1
head=${2:-HEAD}

changed=$(git diff --name-only "$base...$head")
messages=$(git log --format=%B "$base..$head")
authors=$(git log --no-merges --format=%an "$base..$head" | sort -u)

# Dependabot cannot write that line, and its updates are not roadmap work.
if [ "$authors" = 'dependabot[bot]' ]; then
	echo "Roadmap check passed: a dependency update."
	exit 0
fi

if [ -z "$changed" ] || printf '%s\n' "$changed" | grep -qx 'ROADMAP.md' ||
	printf '%s\n' "$messages" | grep -qiE '^Roadmap: none - [^[:space:]]'; then
	echo "Roadmap check passed."
	exit 0
fi

echo "ROADMAP.md was not updated. Update it, or say why not on a line of its own in a commit message:" >&2
echo "    Roadmap: none - fixes a typo in the README" >&2
exit 1
