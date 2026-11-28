# nixpkgs 的三项 Go stdlib patch 会向 consumer 注入资源 store 路径。
# 仅移除这些 patch，保留其余 compiler 行为；供 builder 与中间缓存共用。
# 上游恢复标准资源查找路径且 consumer 验证通过后删除。
{ lib, go }:
go.overrideAttrs (oldAttrs: {
  patches = builtins.filter (
    patch:
    let
      name = builtins.baseNameOf (toString patch);
    in
    !(lib.hasInfix "-iana-etc-" name || lib.hasInfix "-mailcap-" name || lib.hasInfix "-tzdata-" name)
  ) oldAttrs.patches;
})
