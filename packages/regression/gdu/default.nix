# Gdu 的输出错误测试假设无法写入 /，在允许写入 sandbox 根目录时
# 得到 nil error 并 panic。改用确定为非目录的 /dev/null，保留全部 checks。
# 顶层分析器的自制 WaitGroup 还会在计数归零后过早释放后续任务；该分析器
# 使用标准 sync.WaitGroup，保留现有目录统计 parity tests。上游修复两项后删除。
{ gdu }:
gdu.overrideAttrs (old: {
  patches = (old.patches or [ ]) ++ [ ./top-dir-wait-group.patch ];
  postPatch = old.postPatch + ''
    substituteInPlace cmd/gdu/app/app_linux_test.go \
      --replace-fail 'OutputFile: "/xyzxyz"' 'OutputFile: "/dev/null/gdu-output"' \
      --replace-fail '"permission denied"' '"not a directory"'
  '';
})
