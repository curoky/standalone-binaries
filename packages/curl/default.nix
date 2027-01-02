# curl — standalone binary with embedded CA bundle.
#
# Why local:
# 1. Stock curl relies on host CA paths or Nix store paths that cannot be
#    assumed after relocating the artifact.
# 2. Embedding the Mozilla CA bundle at build time (`--with-ca-embed`) keeps
#    curl a single native binary with no wrapper script, preserving native
#    CLI semantics (`-q`/`--disable`, `--next`, `--cacert`/`--capath`,
#    `.curlrc`, and `CURL_CA_BUNDLE`/`SSL_CERT_FILE`/`SSL_CERT_DIR`).
# 3. Disable compile-time default CA file/path detection on Linux (already
#    disabled on Darwin) so `--capath`/`SSL_CERT_DIR` never fails trying to
#    open a missing host bundle.
#
# This is permanent standalone packaging, not an upstream build workaround.
{
  lib,
  curl,
  cacert,
}:

curl.overrideAttrs (old: {
  configureFlags =
    (old.configureFlags or [ ])
    ++ [
      "--with-ca-embed=${cacert}/etc/ssl/certs/ca-bundle.crt"
    ]
    ++ lib.optionals (!curl.stdenv.hostPlatform.isDarwin) [
      "--without-ca-bundle"
      "--without-ca-path"
    ];
})
