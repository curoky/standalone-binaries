# Gocryptfs invokes optional fido2-* tools from PATH rather than linking them.
# Omit libfido2 while its pcsclite dependency fails under musl-static, but
# retain the upstream OpenSSL input for the CGO backend's pkg-config lookup.
{ gocryptfs }:

gocryptfs.override { libfido2 = null; }
