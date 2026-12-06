```
// Catalog: содержимое папки
func Catalog(dir string) ([]fs.DirEntry, error) {return os.ReadDir(dir) }
```