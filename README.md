图片和 base64 互转。正方向把图片文件变成一段 base64 文本，方便贴进 HTML；-d 反向把 base64 还原成图片，还能认 data:image/...;base64, 这种前缀。

用法：
  go-b64img 图.png
  go-b64img -d 文本.txt 还原.png