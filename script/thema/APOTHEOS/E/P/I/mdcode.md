```
// mdCode: код концепта — первый блок ``` в начале его md (до строки ```) и текст после блока; нет — false
func mdCode(p string) (string, string, bool) {
b, err := arca.Read(strings.TrimSuffix(p, ".uic") + ".md")
if err != nil || !strings.HasPrefix(string(b), "```\n") {return "", "", false}
ls := strings.Split(string(b)[4:], "\n")
for i, l := range ls {if l == "```" {return strings.Join(ls[:i], "\n"), strings.Join(ls[i+1:], "\n"), true}}
return "", "", false }
```
[[Read]]
