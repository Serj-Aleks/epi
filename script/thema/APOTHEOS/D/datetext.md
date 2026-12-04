```
// dateText: момент в записи ASON — дата/время и пояс «+1:00»
func dateText(t time.Time) string {
_, off := t.Zone()
sign := "+"
if off < 0 {sign, off = "-", -off}; return t.Format("2006-01-02/15:04:05") + fmt.Sprintf("%s%d:%02d", sign, off/3600, off%3600/60) }
```