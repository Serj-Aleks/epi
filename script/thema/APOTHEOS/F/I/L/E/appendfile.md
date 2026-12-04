```
// appendFile: дописать текст в файл
func appendFile(path, text string) error {
f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
if err != nil {return err}
if _, err := f.WriteString(text); err != nil {f.Close(); return err}; return f.Close() }
```