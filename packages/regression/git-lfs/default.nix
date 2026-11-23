# Git LFS 的 preBuild（也被 goModules 继承）运行 build-platform man-page
# generator，继承 cross Go 的外链默认值却没有 native CC。generator 使用
# native Go 并关闭 CGO；
# target 的静态链接和全部 checks 保持上游值。
# 上游 generator 正确区分 host/target Go 配置后删除。
{
  lib,
  git-lfs,
  nativeGo,
}:
git-lfs.overrideAttrs (_: {
  preBuild = ''
    PATH="${lib.makeBinPath [ nativeGo ]}:$PATH" CGO_ENABLED=0 CC= GOOS= GOARCH= go generate ./commands
  '';
})
