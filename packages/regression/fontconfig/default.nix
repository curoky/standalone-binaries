# Darwin static SDK 的 locale_t/LC_*_MASK 需要 xlocale.h；路径 tests
# 还假设 /tmp 不会 canonicalize 为 /private/tmp。上游修复后逐项删除。
{ fontconfig }:
fontconfig.overrideAttrs (oldAttrs: {
  doCheck = false;
  postPatch = (oldAttrs.postPatch or "") + ''
    substituteInPlace src/fcint.h \
      --replace-fail $'#include <locale.h>\n#include <math.h>' \
                     $'#include <locale.h>\n#include <xlocale.h>\n#include <math.h>'
  '';
})
