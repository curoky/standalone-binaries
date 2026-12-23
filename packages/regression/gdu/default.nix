# Gdu 的输出错误测试假设无法写入 /，在允许写入 sandbox 根目录时
# 得到 nil error 并 panic。改用确定为非目录的 /dev/null，保留全部 checks。
# 上游修复该测试后删除。
{ gdu }:
gdu.overrideAttrs (old: {
  postPatch = old.postPatch + ''
    substituteInPlace cmd/gdu/app/app_linux_test.go \
      --replace-fail 'OutputFile: "/xyzxyz"' 'OutputFile: "/dev/null/gdu-output"' \
      --replace-fail '"permission denied"' '"not a directory"'
  '';
})
