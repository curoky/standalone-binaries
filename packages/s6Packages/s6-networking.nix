# Resolve TCP and TLS helpers through PATH, including the separately packaged
# s6 and execline tools. Preserve LibreSSL's host CA lookup and use /etc/ssl
# for its remaining defaults. Remove once upstream supports this layout.
{
  lib,
  libressl,
  execline,
  s6,
  s6-dns,
  s6-networking,
}:
lib.getOutput "bin" (
  (s6-networking.override {
    inherit execline s6 s6-dns;
    libressl = libressl.overrideAttrs (old: {
      # OPENSSLDIR also sets the install destination. Change only the compiled default.
      postPatch = (old.postPatch or "") + ''
        substituteInPlace crypto/CMakeLists.txt \
          --replace-fail '\"''${OPENSSLDIR}\"' '\"/etc/ssl\"'
      '';
    });
  }).overrideAttrs
    (old: {
      configureFlags = lib.remove "--enable-absolute-paths" old.configureFlags;
    })
)
