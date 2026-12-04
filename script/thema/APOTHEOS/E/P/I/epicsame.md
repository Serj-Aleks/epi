```
// epicSame: собранный текст и файл path — побайтно; расхождение — первая разная строка
func epicSame(text, path string) error {
b, err := os.ReadFile(path)
if err != nil {return fmt.Errorf("нет файла в коде")}
if string(b) == text {return nil}
a, c := strings.Split(text, "\n"), strings.Split(string(b), "\n")
i := 0
for i < len(a) && i < len(c) && a[i] == c[i] {i++}
x, y := []rune(""), []rune("")
if i < len(a) {x = []rune(a[i])}
if i < len(c) {y = []rune(c[i])}
k := 0
for k < len(x) && k < len(y) && x[k] == y[k] {k++}
cut := func(r []rune, end bool) string {
	if end {return "конец"}
	f := max(0, k-20)
	t := min(len(r), f+70)
	s := string(r[f:t])
	if f > 0 {s = "…" + s}
	if t < len(r) {s += "…"}; return s}
return fmt.Errorf("строка %d — в теме «%s», в коде «%s»", i+1, cut(x, i >= len(a)), cut(y, i >= len(c))) }
```