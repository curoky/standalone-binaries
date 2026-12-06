# mise — portable helper lookup and environment-dependent test adjustment.
#
# Why local:
# 1. Nixpkgs patches helper commands to absolute store paths. Artifact hash
#    normalization would leave dead paths, so installed helpers must resolve
#    from the user's PATH.
# 2. New process tests assume FHS coreutils paths and an env-based Python
#    shebang, neither of which exists in the Nix sandbox. Point test-only code
#    at native check tools instead of skipping its protocol coverage.
# 3. The rustup host-name test uses x86_64 musl as its alternate configured host,
#    which equals this build's target and is correctly deduplicated. Use an
#    aarch64 fixture so the test still covers distinct configured/build hosts.
# 4. Rust's argument iterator isn't initialized in a musl constructor. Read
#    the test process command line before nextest's listing probes can race
#    to reset the same fixture directory.
#
# The test changes can regress independently; PATH-based helper lookup is
# permanent portability behavior. Nixpkgs splices the Git check tool onto the
# build platform without a local producer override.
{
  buildPackages,
  lib,
  mise,
}:

mise.overrideAttrs (oldAttrs: {
  postPatch = ''
    substituteInPlace ./src/testing.rs \
      --replace-fail 'std::env::args_os().any(|a| a == "--list")' \
        'std::fs::read("/proc/self/cmdline").expect("read test process command line").split(|&b| b == 0).skip(1).any(|a| a == b"--list")' \
      --replace-fail '/usr/bin/env bash' '${lib.getExe buildPackages.bash}'

    substituteInPlace ./crates/mise-util/src/agecrypt/fixtures/age-plugin-se.py \
      --replace-fail \
        '#!/usr/bin/env python3' \
        '#!${buildPackages.python3}/bin/python3'

    substituteInPlace \
      ./crates/mise-util/src/cmd/tests.rs \
      ./crates/mise-util/src/inline_command.rs \
      --replace-fail \
        '"/usr/bin:/bin"' \
        '"${lib.makeBinPath [ buildPackages.coreutils ]}"'

    substituteInPlace ./crates/mise-util/src/inline_command.rs \
      --replace-fail 'Command::new("/bin/sh")' \
        'Command::new("${lib.getExe' buildPackages.bash "sh"}")'

    substituteInPlace ./src/plugins/core/rust.rs \
      --replace-fail \
        '"x86_64-unknown-linux-musl"' \
        '"aarch64-unknown-linux-musl"' \
      --replace-fail \
        '"stable-x86_64-unknown-linux-musl"' \
        '"stable-aarch64-unknown-linux-musl"'

    patchShebangs --build \
      ./test/data/plugins/**/bin/* \
      ./src/fake_asdf.rs \
      ./src/cli/generate/git_pre_commit.rs \
      ./src/cli/generate/snapshots/*.snap
  '';

  nativeCheckInputs = (oldAttrs.nativeCheckInputs or [ ]) ++ [
    buildPackages.python3
  ];

  postInstall = ''
    installManPage ./man/man1/mise.1

    installShellCompletion \
      --bash ./completions/mise.bash \
      --fish ./completions/mise.fish \
      --zsh ./completions/_mise

    mkdir -p $out/lib/mise
    touch $out/lib/mise/.disable-self-update
  '';
})
