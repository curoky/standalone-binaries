# Darwin rsync 的 Apple iconv ABI 与相对 runtime；native check CC 在 static-build-tools 接线。
{
  rsync,
  libiconv,
}:

(rsync.override { inherit libiconv; }).overrideAttrs (oldAttrs: {
  postInstall = (oldAttrs.postInstall or "") + ''
    oldIconv=$(otool -L "$out/bin/rsync" | awk '/\/nix\/store\/.*libiconv/ { print $1 }')
    if [ -n "$oldIconv" ]; then
      install_name_tool \
        -change "$oldIconv" /usr/lib/libiconv.2.dylib \
        "$out/bin/rsync"
    fi
  '';
})
