#!/bin/sh
root="$(dirname "$(readlink -f "$0")")/.."
export OPENSSL_CONF="${OPENSSL_CONF-$root/etc/ssl/openssl.cnf}"
exec "$root/bin/_openssl" "$@"
