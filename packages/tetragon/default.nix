# Build the agent and BPF objects with native tools. Clang must be unwrapped
# so its BPF target does not inherit Linux toolchain flags.
# Remove the input override when nixpkgs selects a native BPF-capable toolchain.
# The wrapper keeps the shipped BPF objects relocatable without installing a service.
{
  tetragon,
  nativePkgs,
}:
let
  go = nativePkgs.callPackage ../regression/go-build-tool { go = nativePkgs.go_1_27; };
in
tetragon.overrideAttrs (old: {
  nativeBuildInputs = old.nativeBuildInputs ++ [
    go
    nativePkgs.llvmPackages_22.clang-unwrapped
  ];
  buildInputs = [ ];
  propagatedBuildInputs = [ ];

  env = (removeAttrs old.env [ "NIX_CFLAGS_COMPILE" ]) // {
    CLANG_FLAGS = "-Wno-default-const-init-var-unsafe";
    EXTRA_GO_BUILD_FLAGS = "-trimpath";
    GOTOOLCHAIN = "local";
  };

  postPatch = ''
    substituteInPlace bpf/Makefile.defs --replace-fail '/bin/bash' '${nativePkgs.bash}/bin/bash'
  '';

  buildPhase = ''
    runHook preBuild
    make tetragon tetra
    make tetragon-bpf JOBS="$NIX_BUILD_CORES"
    runHook postBuild
  '';

  postInstall = ''
    rm "$out/lib/tetragon/tetragon.conf.d/bpf-lib"
    mv "$out/bin/tetragon" "$out/bin/_tetragon"
    install -m755 ${./tetragon-wrapper.sh} "$out/bin/tetragon"
  '';
})
