# x265 的 postInstall 会删除 static archive；multibit 还需安装 10/12-bit
# archives 并在 pkg-config 中声明。上游正确安装所有 static libraries 后删除。
# 消费方显式选择 multibitdepthSupport，保留各自的 codec profile。
{
  x265,
  multibitdepthSupport ? true,
}:
(x265.override { inherit multibitdepthSupport; }).overrideAttrs {
  postInstall =
    if multibitdepthSupport then
      ''
        install -Dm444 libx265-10.a "$out/lib/libx265-10.a"
        install -Dm444 libx265-12.a "$out/lib/libx265-12.a"
        substituteInPlace "$out/lib/pkgconfig/x265.pc" \
          --replace-fail 'Libs.private: -lc++ -ldl' \
                         'Libs.private: -lx265-10 -lx265-12 -lc++ -ldl'
      ''
    else
      "";
}
