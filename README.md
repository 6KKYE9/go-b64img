# go-b64img

又在终端里为个编码解码去开浏览器搜网页？别了，一行命令的事。

﻿图片和 base64 互转。正方向把图片文件变成一段 base64 文本，方便贴进 HTML；-d 反向把 base64 还原成图片，还能认 data:image/...;base64, 这种前缀。

用法：
  go-b64img 图.png
  go-b64img 图.png -o 图.txt           # 编码结果写到文件
  go-b64img -url 图.png                # 用 URL-safe 字母表
  go-b64img -line 64 图.png            # 每 64 字符换一行
  go-b64img -d 文本.txt 还原.png        # 解码还原成文件
  echo "data:image/png;base64,xxxx" | go-b64img -d - 还原.png

参数：
  -d          解码：把 base64 文本还原成文件
  -url        用 URL-safe 字母表（把 +/ 换成 -_）
  -line N     每 N 个字符换一行（0 表示不换行）
  -o 文件     编码时把结果写到该文件，不给就打到标准输出

测试：
  go test
