# Stock Hurl relies on libcurl for default certificate lookup. Bundle a CA
# file for relocated installs and preserve explicit CLI and request-level
# certificate options. Keep this packaging while stock needs external trust roots.
# On Darwin openssl-sys probes Homebrew first and curl-sys requests -lcurl
# without its private dependencies. libunistring also needs the GNU libiconv
# archive. Drop these overrides when stock uses nixpkgs OpenSSL and links
# static libcurl with its full dependency list.
{
  lib,
  runCommand,
  hurl,
  cacert,
  libiconvReal,
  openssl,
}:
let
  cli =
    if hurl.stdenv.hostPlatform.isDarwin then
      hurl.overrideAttrs (old: {
        env = (old.env or { }) // {
          CARGO_TARGET_AARCH64_APPLE_DARWIN_RUSTFLAGS = "-C link-arg=${lib.getLib libiconvReal}/lib/libiconv.a";
          LIBCURL_STATIC = "1";
          OPENSSL_INCLUDE_DIR = "${lib.getDev openssl}/include";
          OPENSSL_LIB_DIR = "${lib.getLib openssl}/lib";
        };
        postPatch = (old.postPatch or "") + ''
          patch -d "$cargoDepsCopy"/source-registry-*/curl-sys-* -p1 < ${./curl-sys-use-pkg-config.patch}
        '';
      })
    else
      hurl;
in
runCommand hurl.name
  {
    inherit (hurl) meta pname version;
    buildInputs = [ cli ];
  }
  ''
    mkdir -p "$out"
    cp -a ${cli}/bin ${cli}/share "$out/"
    chmod u+w "$out/bin" "$out/share"
    install -Dm444 ${cacert}/etc/ssl/certs/ca-bundle.crt "$out/share/hurl/ca-bundle.crt"
    mv "$out/bin/hurl" "$out/bin/_hurl"

    cat > "$out/bin/hurl" <<'EOF'
    #!/bin/sh
    wrapper=$(readlink -f "$0") || exit 1
    bin_dir=''${wrapper%/*}

    for arg do
      case "$arg" in
        --cacert|--cacert=*) exec "$bin_dir/_hurl" "$@" ;;
        --) break ;;
      esac
    done

    exec "$bin_dir/_hurl" --cacert "$bin_dir/../share/hurl/ca-bundle.crt" "$@"
    EOF
    chmod +x "$out/bin/hurl"
  ''
