```
// Info: сведения — папка ли, закрыт ли для записи; нет — ошибка
func Info(path string) (fs.FileInfo, error) {return os.Stat(path) }
```