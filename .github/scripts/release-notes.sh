#!/usr/bin/env bash
# Writes the release notes to stdout: the version's section of CHANGELOG.md,
# then how to verify a download. Fails when CHANGELOG.md has no section for
# the version, so such a release is not made.
#
# Usage: .github/scripts/release-notes.sh TAG VISIBILITY, from the repository
# root, with GITHUB_REPOSITORY set; VISIBILITY is the repository's
# (public, private), which decides whether provenance is attested.
set -euo pipefail

tag="$1"
visibility="$2"

section="$(mktemp)"
trap 'rm -f "$section"' EXIT
awk -v v="${tag#v}" '
  $0 ~ "^## \\[" v "\\]" { on = 1; next }
  on && /^## \[|^\[[^]]+\]: / { exit }
  on { print }
' CHANGELOG.md >"$section"
if ! grep -q '[^[:space:]]' "$section"; then
  echo "CHANGELOG.md has no section for ${tag#v}" >&2
  exit 1
fi

cat "$section"
echo
echo "## Verifying a download"
echo
echo "\`sha256sum --ignore-missing -c checksums.txt\` checks the files you downloaded against \`checksums.txt\`."
echo
if [ "$visibility" = public ]; then
  echo "Each archive, each SBOM and \`checksums.txt\` carries a build-provenance attestation. This proves that the file was built on a GitHub-hosted runner by \`.github/workflows/release.yml\` of ${GITHUB_REPOSITORY}, from the tag ${tag}:"
  echo
  echo '```sh'
  echo "gh attestation verify <file> --repo ${GITHUB_REPOSITORY} --signer-workflow ${GITHUB_REPOSITORY}/.github/workflows/release.yml --source-ref refs/tags/${tag} --deny-self-hosted-runners"
  echo '```'
else
  echo "Provenance is not attested while the repository is private; verify with \`checksums.txt\`."
fi
