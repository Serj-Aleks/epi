```
// copyTree: копия файла или папки src в dst со всем содержимым (epicBuild)
func copyTree(src, dst string) error {
return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
	if err != nil {return err}
	if d.IsDir() {return nil}
	rel, _ := filepath.Rel(src, p)
	return arca.CopyFile(p, filepath.Join(dst, rel)) }) }
```
[[CopyFile]]
