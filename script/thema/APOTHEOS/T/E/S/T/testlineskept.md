```
// Перевод строки отделяет предикации и сохраняется в каноническом тексте
func TestLinesKept(t *testing.T) {
src := "A : 1\nB : [ X : 2\n  Y : 3 ] C\nD"
v, err := Parse(src)
if err != nil {t.Fatal(err)}
got := Canon(v)
want := "A : 1\nB : [ X : 2\nY : 3 ] C\nD"
if got != want {t.Fatalf("канонический текст:\n%q\nожидалось\n%q", got, want)}
rv, _ := Parse(got)
if Canon(rv) != got {t.Fatal("повторный обход меняет текст")} }
```
[[Canon]] [[Parse]]
