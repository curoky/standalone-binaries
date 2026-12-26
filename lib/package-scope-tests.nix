{
  lib,
  pkgs,
  pkgsStatic,
}:
let
  graphitePkgs = import ../packages/regression/graphite2 {
    inherit pkgsStatic;
    nativePkgs = pkgs;
  };
  gnutlsPkgs = import ../packages/regression/gnutls { inherit pkgsStatic lib; };
  libbsdPkgs = import ../packages/regression/libbsd { inherit pkgsStatic lib; };
  libresslPkgs = import ../packages/regression/libressl { inherit pkgsStatic lib; };
  llhttpPkgs = import ../packages/regression/llhttp { inherit pkgsStatic lib; };
  skaware = pkgsStatic.callPackage ../packages/regression/skaware-build-tools { nativePkgs = pkgs; };
  hasInput = expected: inputs: builtins.any (input: input.drvPath == expected.drvPath) inputs;
  failures = lib.runTests {
    testGraphiteBuildPython = {
      expr = graphitePkgs.graphite2.drvPath;
      expected = (pkgsStatic.graphite2.override { python3 = pkgs.python3; }).drvPath;
    };
    testHarfbuzzUsesGraphiteScope = {
      expr = hasInput graphitePkgs.graphite2 (
        graphitePkgs.harfbuzz.buildInputs ++ graphitePkgs.harfbuzz.propagatedBuildInputs
      );
      expected = true;
    };
    testAwsLcBuildPlatformGo = {
      expr = hasInput pkgs.go pkgsStatic.aws-lc.depsBuildBuild;
      expected = true;
    };
    testAwsLcUnprefixedBuildPlatformGo = {
      expr = hasInput pkgs.go (pkgsStatic.aws-lc.override { symbolPrefix = null; }).depsBuildBuild;
      expected = true;
    };
    testGraphiteScopeLeavesNativeProducerUnchanged = {
      expr = graphitePkgs.buildPackages.graphite2.drvPath == pkgsStatic.buildPackages.graphite2.drvPath;
      expected = true;
    };
    testNewProducerScopesLeaveNativeProducersUnchanged = {
      expr =
        gnutlsPkgs.buildPackages.gnutls.drvPath == pkgsStatic.buildPackages.gnutls.drvPath
        && gnutlsPkgs.buildPackages.leancrypto.drvPath == pkgsStatic.buildPackages.leancrypto.drvPath
        && libbsdPkgs.buildPackages.libbsd.drvPath == pkgsStatic.buildPackages.libbsd.drvPath
        && libresslPkgs.buildPackages.libressl.drvPath == pkgsStatic.buildPackages.libressl.drvPath
        && llhttpPkgs.buildPackages.llhttp.drvPath == pkgsStatic.buildPackages.llhttp.drvPath;
      expected = true;
    };
    testGnutlsScopeClearsDisallowedReferencesOnStatic = {
      expr = gnutlsPkgs.gnutls.disallowedReferences or [ ];
      expected = [ ];
    };
    testGnutlsUsesLeancryptoScope = {
      expr = hasInput gnutlsPkgs.leancrypto (
        gnutlsPkgs.gnutls.buildInputs ++ gnutlsPkgs.gnutls.propagatedBuildInputs
      );
      expected = true;
    };
    testNewProducerScopesOverrideStaticTarget = {
      expr =
        gnutlsPkgs.gnutls.drvPath != pkgsStatic.gnutls.drvPath
        && gnutlsPkgs.leancrypto.drvPath != pkgsStatic.leancrypto.drvPath
        && (libbsdPkgs.libbsd.drvPath != pkgsStatic.libbsd.drvPath) == pkgsStatic.stdenv.hostPlatform.isMusl
        && (libresslPkgs.libressl.drvPath != pkgsStatic.libressl.drvPath)
          == pkgsStatic.stdenv.hostPlatform.isMusl
        && (llhttpPkgs.llhttp.drvPath != pkgsStatic.llhttp.drvPath)
          == pkgsStatic.stdenv.hostPlatform.isx86_64;
      expected = true;
    };
    testSkawareToolsUseNativePkgConfig = {
      expr = builtins.all (name: hasInput pkgs.pkg-config skaware.${name}.nativeBuildInputs) [
        "skalibs"
        "execline"
        "s6"
        "s6-dns"
        "s6-linux-init"
        "s6-linux-utils"
        "s6-networking"
        "s6-portable-utils"
        "s6-rc"
      ];
      expected = true;
    };
  };
in
if failures != [ ] then
  throw "package scope tests failed: ${builtins.toJSON failures}"
else
  pkgs.runCommand "package-scope-tests" { } ''
    touch "$out"
  ''
