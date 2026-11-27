#!/usr/bin/env bash
# The release gate: succeeds when CI (.github/workflows/ci.yml) concluded
# "success" on a push of COMMIT to BRANCH in this repository, as the GitHub
# API reports it. A run still queued or in progress is waited for, up to 20
# minutes, so a tag may be pushed together with the commit. Anything else
# fails, closed: no run, a failed or cancelled run, a run on another branch,
# from a pull request or from a fork, an error of the API.
#
# Usage: .github/scripts/ci-passed.sh COMMIT BRANCH, with GH_TOKEN (actions:
# read) and GITHUB_REPOSITORY set, as in a workflow. Needs gh and jq.
set -euo pipefail

sha="$1"
branch="$2"
wait_for=$((20 * 60))
deadline=$((SECONDS + wait_for))

while :; do
  resp="$(gh api --method GET "repos/${GITHUB_REPOSITORY}/actions/workflows/ci.yml/runs" \
    -f head_sha="$sha" -f branch="$branch" -f event=push -F per_page=100)"
  runs="$(jq --arg repo "$GITHUB_REPOSITORY" --arg sha "$sha" --arg branch "$branch" '
    [.workflow_runs[]
      | select(.head_sha == $sha and .head_branch == $branch and .event == "push"
          and .path == ".github/workflows/ci.yml" and .head_repository.full_name == $repo)
      | {status, conclusion, url: .html_url}]' <<<"$resp")"
  passed="$(jq -r '[.[] | select(.status == "completed" and .conclusion == "success") | .url][0] // empty' <<<"$runs")"
  if [ -n "$passed" ]; then
    if [ "${GITHUB_EVENT_NAME:-}" = push ] && [ "${GITHUB_REF_TYPE:-}" = tag ]; then
      tip="$(gh api "repos/${GITHUB_REPOSITORY}/git/ref/heads/main" --jq .object.sha)"
      [ "$tip" = "$sha" ] || { echo "main now points to $tip; refusing to release $sha" >&2; exit 1; }
    fi
    echo "CI passed for $sha on a push to $branch: $passed"
    exit 0
  fi
  pending="$(jq '[.[] | select(.status != "completed")] | length' <<<"$runs")"
  if [ "$pending" -eq 0 ]; then
    echo "no CI run on a push of $sha to $branch concluded success; nothing is released:" >&2
    jq -r '.[] | "  \(.conclusion // .status)  \(.url)"' <<<"$runs" >&2
    exit 1
  fi
  if [ "$SECONDS" -ge "$deadline" ]; then
    echo "CI for $sha on $branch has not finished within $((wait_for / 60)) minutes; nothing is released" >&2
    exit 1
  fi
  echo "waiting for $pending CI run(s) of $sha on $branch"
  sleep 20
done
