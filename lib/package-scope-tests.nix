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
  libbsdPkgs = import ../packages/regression/libbsd { inherit pkgsStatic lib; };
  libresslPkgs = import ../packages/regression/libressl { inherit pkgsStatic lib; };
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
        libbsdPkgs.buildPackages.libbsd.drvPath == pkgsStatic.buildPackages.libbsd.drvPath
        && libresslPkgs.buildPackages.libressl.drvPath == pkgsStatic.buildPackages.libressl.drvPath;
      expected = true;
    };
    testNewProducerScopesOverrideStaticTarget = {
      expr =
        (libbsdPkgs.libbsd.drvPath != pkgsStatic.libbsd.drvPath) == pkgsStatic.stdenv.hostPlatform.isMusl
        && (libresslPkgs.libressl.drvPath != pkgsStatic.libressl.drvPath)
          == pkgsStatic.stdenv.hostPlatform.isMusl;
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
