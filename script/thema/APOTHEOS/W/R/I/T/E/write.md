```
// Write: записать целиком — через временный файл, папки создаются
func Write(path string, b []byte) error {
if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {return err}
tmp := path + ".tmp"
if err := os.WriteFile(tmp, b, 0644); err != nil {return err}; return os.Rename(tmp, path) }
```