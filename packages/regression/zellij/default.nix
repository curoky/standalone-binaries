# Zellij 0.46 默认同时构建 GUI terminal，并为 Linux 添加动态 GL/X11/Wayland
# rpath；这些依赖不支持 musl-static。保留终端复用器与 web server，只移除独立
# GUI terminal feature 和动态库 fixup。上游按 static target 禁用 GUI 后删除。
{ zellij-unwrapped }:
zellij-unwrapped.overrideAttrs (old: {
  postPatch = old.postPatch + ''
    substituteInPlace Cargo.toml \
      --replace-fail ', "terminal"' ""
  '';
  postFixup = "";
})
