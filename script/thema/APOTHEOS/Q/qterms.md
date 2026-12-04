```
// qterms: слова запроса — строчными, разделитель «&»
func qterms(q string) []string {
var ts []string
for _, t := range strings.Split(strings.ToLower(q), "&") {if t = strings.TrimSpace(t); t != "" {ts = append(ts, t)}}; return ts }
```