```
// exists: файл есть
func exists(path string) bool {_, err := os.Stat(path); return err == nil }
```