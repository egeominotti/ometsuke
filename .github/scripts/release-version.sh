#!/usr/bin/env bash
# Check that the event, release tag and both published version fields agree.
set -euo pipefail

if [ "$EVENT" = push ]; then
  tag="$REF_NAME"
elif [ "$DRY_RUN" = true ]; then
  tag="v$(jq -r .version web/package.json)"
else
  echo "a run by hand is always a dry run; a release is published only from a tag push"
  exit 1
fi
if ! [[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "tag $tag is not a version vMAJOR.MINOR.PATCH; nothing is released"
  exit 1
fi

want="${tag#v}"
web="$(jq -r .version web/package.json)"
api="$(awk '/^info:/ { on = 1; next } on && /^[^ ]/ { exit } on && $1 == "version:" { print $2; exit }' api/openapi.yaml)"
ok=1
[ "$web" = "$want" ] || { echo "web/package.json says version $web, the tag $want"; ok=0; }
[ "$api" = "$want" ] || { echo "api/openapi.yaml says info.version $api, the tag $want"; ok=0; }
[ "$ok" = 1 ] || exit 1
echo "web/package.json and api/openapi.yaml state $want"
echo "tag=$tag" >> "$GITHUB_OUTPUT"
echo "commit=$(git rev-parse HEAD)" >> "$GITHUB_OUTPUT"
