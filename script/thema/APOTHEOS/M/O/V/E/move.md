```
// Move: переместить from в to, папки to создаются
func Move(from, to string) error {
if err := os.MkdirAll(filepath.Dir(to), 0755); err != nil {return err}; return os.Rename(from, to) }
```