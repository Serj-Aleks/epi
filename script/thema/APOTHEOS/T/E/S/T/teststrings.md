```
func TestStrings(t *testing.T) {
v, err := Parse(`"a \"b\" \\ c\nd"`)
if err != nil || v[0].Text != "a \"b\" \\ c\nd" {t.Fatalf("экранирование: %v %q", err, v)}
v, err = Parse("''строка\nс \"кавычками\" и \\''")
if err != nil || v[0].Text != "строка\nс \"кавычками\" и \\" {t.Fatalf("длинная строка: %v %q", err, v)}
v, err = Parse(`[ <a href="x"> </a> ]`)
if err != nil || v[0].Items[0].Text != `a href="x"` || v[0].Items[1].Text != "/a" {t.Fatalf("тег с атрибутом: %v %v", err, v)} }
```
[[Parse]]