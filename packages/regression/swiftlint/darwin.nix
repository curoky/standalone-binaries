# 上游预编译的 macOS 二进制带有 `/usr/lib/swift` 和构建机 Xcode 目录的 LC_RPATH，
# 不符合 artifact 的可搬运约束。其依赖均为系统库绝对路径，不使用 `@rpath`，因此直接
# 删除全部 rpath；cctools 会为 linker-signed 二进制重新生成 ad-hoc 签名。
# 上游发布的二进制不再携带这些 rpath 后删除。
{
  swiftlint,
  cctools,
}:

swiftlint.overrideAttrs (oldAttrs: {
  nativeBuildInputs = (oldAttrs.nativeBuildInputs or [ ]) ++ [ cctools ];
  postInstall = (oldAttrs.postInstall or "") + ''
    rpathFlags=()
    while IFS= read -r rpath; do
      rpathFlags+=(-delete_rpath "$rpath")
    done < <(otool -arch arm64 -l "$out/bin/swiftlint" \
      | sed -n '/cmd LC_RPATH/,/path /s/^ *path \(.*\) (offset [0-9]*)$/\1/p')
    install_name_tool "''${rpathFlags[@]}" "$out/bin/swiftlint"
  '';
})
