{
  pkgs,
  artifactTool,
  validateNativeBuildInputs,
  arm64Binutils ? null,
}:
name: drv:
let
  isDarwin = pkgs.stdenv.hostPlatform.isDarwin;
  allowDynamicElf = name == "nsight-systems";
  validatedDrv = validateNativeBuildInputs drv;
in
pkgs.runCommand "${name}-standalone"
  {
    outputs = [
      "out"
      "archive"
    ];
    nativeBuildInputs = [
      artifactTool
    ]
    ++ pkgs.lib.optional (!isDarwin) pkgs.buildPackages.binutils
    # artifact uses cctools for guarded Mach-O relocation and the Darwin
    # host's /usr/bin/codesign to preserve existing signature entitlements.
    # sigtool 0.1.3 cannot preserve signature metadata.
    ++ pkgs.lib.optional isDarwin pkgs.darwin.cctools;
  }
  (
    pkgs.lib.optionalString (arm64Binutils != null) ''
      mkdir "$TMPDIR/arm64-binutils"
      ln -s ${arm64Binutils}/bin/${arm64Binutils.targetPrefix}strip "$TMPDIR/arm64-binutils/strip"
      export PATH="$TMPDIR/arm64-binutils:$PATH"
    ''
    + ''
      artifact \
        --source ${validatedDrv} \
        --output "$out" \
        --archive "$archive" \
        --name ${pkgs.lib.escapeShellArg name} \
        --platform ${if isDarwin then "darwin" else "linux"} \
        ${pkgs.lib.optionalString allowDynamicElf "--allow-dynamic-elf"}
    ''
    + pkgs.lib.optionalString (arm64Binutils != null) ''
      find "$out" -type f -print0 > "$TMPDIR/artifact-files"
      while IFS= read -r -d $'\0' path; do
        if [[ "$(od -An -N4 -tx1 -- "$path")" == ' 7f 45 4c 46' ]]; then
          header=$(LC_ALL=C readelf -h -- "$path")
          if ! grep -Eq '^[[:space:]]*Machine:[[:space:]]+AArch64$' <<< "$header"; then
            echo "Expected an AArch64 ELF at $path" >&2
            exit 1
          fi
        fi
      done < "$TMPDIR/artifact-files"
    ''
  )
