#!/usr/bin/env bash
# Local unsigned candidate assembly only. Never tags, uploads or publishes.
set -euo pipefail
[[ $# -eq 1 && -n "$1" ]] || { echo 'Usage: bash tools/prepare-release.sh NEW_OUTPUT_DIRECTORY' >&2; exit 2; }
destination="$1"
[[ ! -e "$destination" && ! -L "$destination" ]] || { echo 'Output already exists; use a fresh directory.' >&2; exit 2; }
mkdir -p -- "$(dirname -- "$destination")"
stage=$(mktemp -d "$(dirname -- "$destination")/.siaas-release.XXXXXXXX")
trap 'rm -rf -- "$stage"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
targets=linux/amd64,linux/arm64,darwin/amd64,darwin/arm64,windows/amd64,windows/arm64
installers=(install.sh install.ps1)
identity=$(go run ./cmd/siaas --version)
[[ "$identity" =~ ^siaas\ [0-9]+\.[0-9]+\.[0-9]+$ ]]
if [[ "$identity" == "siaas 0.3.0" ]]; then
  targets=linux/amd64
  installers=()
fi
go run ./tools/build -targets "$targets" -out "$stage"
read -r schema version < "$stage/cli-release-v1.txt"
[[ "$identity" == "siaas $version" && "$schema" == siaas-cli-release-v1 && "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
if [[ "$version" == 0.3.0 ]]; then
  [[ "$targets" == linux/amd64 && ${#installers[@]} == 0 ]]
  [[ "$(wc -l < "$stage/cli-release-v1.txt")" == 2 ]]
  grep -Eq '^linux amd64 siaas-cli_0\.3\.0_linux_amd64 [a-f0-9]{64} [1-9][0-9]*$' "$stage/cli-release-v1.txt"
else
  cp -- "${installers[@]}" "$stage/"
fi
cp -- "docs/releases/v$version.md" "$stage/RELEASE_NOTES.md"
cmp LICENSE "$stage/LICENSE"
cmp internal/cli/NOTICE.txt "$stage/GO-LICENSE.txt"
cmp README.md "$stage/README.md"
for script in "${installers[@]}"; do
  # Standalone downloads must retain the complete original-work grant.
  sed 's/^/# /;s/^# $/#/' LICENSE | cmp - <(tail -n "$(wc -l < LICENSE)" "$stage/$script")
done
(
  cd "$stage"
  # The build already covers the executables, both licenses and README.
  sha256sum cli-release-v1.txt "${installers[@]}" RELEASE_NOTES.md >> SHA256SUMS
  sha256sum --check --strict SHA256SUMS
  # Every distributed file except SHA256SUMS must occur exactly once.
  diff -u <(printf '%s\n' * | grep -vx SHA256SUMS | LC_ALL=C sort) \
          <(cut -c67- SHA256SUMS | LC_ALL=C sort)
)
# Output is intentionally fresh: no stale release metadata or artifacts survive.
[[ ! -e "$destination" && ! -L "$destination" ]]
mv -T -- "$stage" "$destination"
printf 'Prepared unsigned local candidate: %s\n' "$destination"
