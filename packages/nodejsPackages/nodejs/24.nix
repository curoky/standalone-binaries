# Node.js 24 — versioned musl-static runtime.
#
# Why local:
# 1. Ada's tests expect fuzzer executables that its static build does not
#    produce, so disable only that dependency's checks.
# 2. Static stdenv appends autotools flags that Node's Python configure script
#    rejects; remove `--enable-static` and `--disable-shared` from that input.
# 3. System Brotli is split into archives whose one-pass link order leaves
#    common symbols unresolved. Use Node's matched bundled copy.
# 4. Node's checks build `.node` shared addons with a non-PIC static CRT and fail
#    on `__TMC_END__` relocations, so checks remain disabled.
# 5. The static adapter propagates dependency development outputs into `out`,
#    violating Node's closure checks. Keep them as build-only inputs.
#
# The Node 24 output is a product version. Regress each build workaround
# independently when stock `pkgsStatic.nodejs_24` supports it.
{
  lib,
  pkgsStatic,
}:

let
  pkgsStaticNode = pkgsStatic.extend (
    _: prev: {
      ada = prev.ada.overrideAttrs { doCheck = false; };
    }
  );

  patchedNode = pkgsStaticNode.nodejs-slim_24.overrideAttrs (old: {
    configureFlags = builtins.filter (
      f:
      f != "--enable-static"
      && f != "--disable-shared"
      # System Brotli's split archives leave common symbols unresolved.
      && f != "--shared-brotli"
      && !(lib.hasPrefix "--shared-brotli-libpath=" f)
    ) old.configureFlags;
    buildInputs = builtins.filter (p: !(lib.hasInfix "brotli" (p.name or ""))) (
      (old.buildInputs or [ ]) ++ (old.propagatedBuildInputs or [ ])
    );
    propagatedBuildInputs = [ ];
    # The check phase builds native test addons (test/js-native-api/*,
    # build-{js-native,node}-api-tests) which link `.node` shared objects.
    # Under the fully static (musl) gcc toolchain that fails with `relocation
    # R_X86_64_32 against hidden symbol __TMC_END__ can not be used when making
    # a shared object` (static CRT crtbeginT.o is not PIC). These test addons
    # are irrelevant to the node binary, so skip the checks.
    doCheck = false;
  });
in
patchedNode.overrideAttrs (_: {
  pname = "nodejs-slim24";
  __intentionallyOverridingVersion = true;
})
