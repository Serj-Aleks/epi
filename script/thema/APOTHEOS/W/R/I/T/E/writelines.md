```
// WriteLines: строки целиком (Write)
func WriteLines(path string, lines []string) error {return Write(path, []byte(strings.Join(lines, "\n")+"\n")) }
```
[[Write]]
