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
