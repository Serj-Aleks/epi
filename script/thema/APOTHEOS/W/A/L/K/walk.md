```
// Walk: обход папки со всем содержимым
func Walk(root string, fn fs.WalkDirFunc) error {return filepath.WalkDir(root, fn) }
```