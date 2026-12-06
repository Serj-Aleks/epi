```
// Lock: закрыть для записи (закрытый сеанс)
func Lock(path string) error {return os.Chmod(path, 0444) }
```