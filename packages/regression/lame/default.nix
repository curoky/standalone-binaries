# LAME decoder 向 static archive 添加未声明的 mpg123 依赖；仅禁 decoder。
# 上游正确声明并支持该 static 依赖后删除，MP3 encoder 保留。
{ lame }:
lame.override { decoderSupport = false; }
