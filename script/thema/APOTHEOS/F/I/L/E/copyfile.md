```
// copyFile: копия файла src в dst, папки создаются (clone, import, union)
func copyFile(src, dst string) error {
if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {return err}
in, err := os.Open(src)
if err != nil {return err}
defer in.Close()
out, err := os.Create(dst)
if err != nil {return err}
if _, err = io.Copy(out, in); err != nil {out.Close(); return err}; return out.Close() }
```