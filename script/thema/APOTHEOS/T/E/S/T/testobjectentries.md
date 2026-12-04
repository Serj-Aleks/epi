```
func TestObjectEntries(t *testing.T) {
v, err := Parse(`{ start-time : 10:30 stop-time : start-time + 3:00 }`)
if err != nil {t.Fatal(err)}
es := v[0].Entries()
if len(es) != 2 || es[1].Key.Text != "stop-time" || Canon(es[1].Value) != "start-time + 3:00" {t.Fatalf("значение до следующего терма-определения: %+v", es)} }
```
[[Canon]] [[Entries]] [[Parse]]