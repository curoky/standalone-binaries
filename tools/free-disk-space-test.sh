#!/usr/bin/env bash
set -euo pipefail

script="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)/free-disk-space.sh"
fixture=$(mktemp -d)
trap 'rm -rf -- "$fixture"' EXIT
export fixture

# Redirect every privileged deletion into a disposable filesystem fixture.
# shellcheck disable=SC2329
sudo() {
  if [[ "$#" -lt 4 || "$1" != rm || "$2" != -rf || "$3" != -- ]]; then
    echo "Unexpected privileged command: $*" >&2
    return 1
  fi
  shift 3
  local path
  for path in "$@"; do
    case "$path" in
      /opt/hostedtoolcache | /opt/pipx | /usr/local/lib/android | \
        /usr/local/.ghcup | /usr/local/share/chromium | \
        /usr/local/share/powershell | /usr/local/share/vcpkg | \
        /usr/local/aws-cli | /usr/local/aws-sam-cli | /usr/share/dotnet | \
        /usr/share/swift | /usr/share/miniconda | /usr/share/sbt | \
        /usr/share/kotlinc | /usr/lib/jvm | /usr/lib/google-cloud-sdk | \
        /usr/lib/firefox)
        command rm -rf -- "$fixture$path"
        ;;
      *)
        echo "Unexpected cleanup target: $path" >&2
        return 1
        ;;
    esac
  done
}
df() { :; }
free() { :; }
export -f sudo df free

preserved=(
  /opt/runner-cache/2.338.2/externals/node24/bin/node
  /opt/actionarchivecache/checkout/action.yml
  /home/runner/work/repo/source.nix
  /usr/lib/libicu.so
  /usr/bin/git
)
removed=(/opt/hostedtoolcache /usr/local/lib/android /usr/share/dotnet)
for path in "${preserved[@]}"; do
  mkdir -p -- "$(dirname -- "$fixture$path")"
  printf 'preserved\n' >"$fixture$path"
done
for path in "${removed[@]}"; do
  mkdir -p -- "$fixture$path"
  touch "$fixture$path/sdk"
done
mkdir -p "$fixture/home/runner/actions-runner"
ln -s "$fixture/opt/runner-cache" "$fixture/home/runner/actions-runner/cached"

GITHUB_ACTIONS=true RUNNER_OS=Linux bash "$script"
for path in "${preserved[@]}"; do
  [[ -f "$fixture$path" ]] || { echo "Removed protected path: $path" >&2; exit 1; }
done
test -f "$fixture/home/runner/actions-runner/cached/2.338.2/externals/node24/bin/node"
for path in "${removed[@]}"; do
  [[ ! -e "$fixture$path" ]] || { echo "Did not remove SDK: $path" >&2; exit 1; }
done

for environment in false:Linux true:macOS; do
  mkdir -p "$fixture/opt/hostedtoolcache"
  IFS=: read -r actions os <<<"$environment"
  if GITHUB_ACTIONS="$actions" RUNNER_OS="$os" bash "$script" >"$fixture/refused.log" 2>&1; then
    echo "Cleanup unexpectedly accepted $environment" >&2
    exit 1
  fi
  grep -q 'only supported on Linux GitHub Actions runners' "$fixture/refused.log"
  test -d "$fixture/opt/hostedtoolcache"
done

sudo() { return 1; }
export -f sudo
if GITHUB_ACTIONS=true RUNNER_OS=Linux bash "$script"; then
  echo "Cleanup ignored a failed deletion." >&2
  exit 1
fi

echo "Disk cleanup regression tests passed."
