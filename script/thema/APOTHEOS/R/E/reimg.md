```
// reImg: картинка в контенте — md ![…](файл) или html <img src="файл">
var reImg = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)\)|<img[^>]*\ssrc="([^"]+)"`)
```