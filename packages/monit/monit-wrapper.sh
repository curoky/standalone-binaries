#!/bin/sh
set -eu

entry=$(readlink -f "$0")
root=${entry%/bin/monit}
export SSL_CERT_FILE="${SSL_CERT_FILE-$root/share/monit/ca-bundle.crt}"
exec "$root/bin/_monit" "$@"
