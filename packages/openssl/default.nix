# OpenSSL 的 c_rehash binary wrapper 动态链接 musl，且硬编码 openssl 的
# store 路径；req 还依赖被拆分到 etc output 的 openssl.cnf。打包配置并使用
# 相对 shell 入口定位它，c_rehash 调用同包 openssl rehash。上游入口能搬迁
# 定位程序与配置后再评估该包装，保留完整命令集与用户配置环境变量。
{ openssl, symlinkJoin }:
symlinkJoin {
  name = "openssl-portable-${openssl.version}";
  inherit (openssl) version;
  paths = [
    openssl.bin
    openssl.etc
  ];
  postBuild = ''
    mv "$out/bin/openssl" "$out/bin/_openssl"
    cp ${./openssl-wrapper.sh} "$out/bin/openssl"
    rm "$out/bin/c_rehash"
    cp ${./c_rehash-wrapper.sh} "$out/bin/c_rehash"
    chmod +x "$out/bin/openssl" "$out/bin/c_rehash"
  '';
  meta = removeAttrs openssl.meta [ "outputsToInstall" ];
}
