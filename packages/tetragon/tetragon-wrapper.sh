#!/bin/sh
set -eu

entry=$(readlink -f "$0")
root=${entry%/bin/tetragon}
export TETRAGON_BPF_LIB="${TETRAGON_BPF_LIB:-$root/lib/tetragon/bpf}"
exec "$root/bin/_tetragon" "$@"
