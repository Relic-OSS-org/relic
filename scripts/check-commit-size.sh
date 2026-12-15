#!/usr/bin/env bash
# Fails if any commit in BASE..HEAD touches more than MAX_FILES files.
# Small commits are reviewable and revertable; one commit per logical step.
# Mechanical bulk changes may opt out by putting [bulk] in the subject line.
#
# Usage: scripts/check-commit-size.sh [BASE] [HEAD]   (default: origin/main HEAD)
set -euo pipefail

base="${1:-origin/main}"
head="${2:-HEAD}"
max="${MAX_FILES:-12}"
fail=0

for c in $(git rev-list --no-merges "$base..$head"); do
  subject=$(git log -1 --format=%s "$c")
  count=$(git show --no-renames --pretty=format: --name-only "$c" | grep -c . || true)
  if [ "$count" -gt "$max" ] && [[ "$subject" != *"[bulk]"* ]]; then
    echo "::error::$(git rev-parse --short "$c") touches $count files (max $max): $subject"
    echo "  Split it into one commit per logical step, or add [bulk] to the subject if it is a mechanical change."
    fail=1
  fi
done

exit $fail
