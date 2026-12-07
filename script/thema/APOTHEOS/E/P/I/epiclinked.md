```
// EpicLinked: строка ссылок под кодом концептов Go и js — вычисленные связи ls; строка ссылок — последняя после кода, только из [[Имя]];
// ответ — концепты, у которых она расходится: расхождение и новый текст md (прочий текст после кода — трансклюзии концепта файла — остаётся, строка ссылок — последней)
func EpicLinked(idx map[string]string, segs map[string][]epicSeg, ls map[string][]string) []EpicLink {
var out []EpicLink
done := map[string]bool{}
for rel, ss := range segs {
	if !strings.HasSuffix(rel, ".go") && !strings.HasSuffix(rel, ".js") {continue}
	for _, s := range ss {
		k := strings.ToLower(s.name)
		if done[k] {continue}
		done[k] = true
		code, rest, _ := mdCode(idx[k])
		lines := strings.Split(strings.TrimRight(rest, "\n"), "\n")
		var have []string
		if last := strings.TrimSpace(lines[len(lines)-1]); reLinks.MatchString(last) {
			have, lines = strings.Fields(strings.NewReplacer("[[", " ", "]]", " ").Replace(last)), lines[:len(lines)-1]}
		want := ls[k]
		var diff []string
		for _, n := range want {if !format.Has(have, n) {diff = append(diff, "+"+n)}}
		for _, n := range have {if !format.Has(want, n) {diff = append(diff, "−"+n)}}
		if len(diff) == 0 {continue}
		text := "```\n" + code + "\n```"
		if b := strings.TrimRight(strings.Join(lines, "\n"), "\n"); strings.TrimSpace(b) != "" {text += "\n" + b + "\n"} else if len(want) > 0 {text += "\n"}
		if len(want) > 0 {text += "[[" + strings.Join(want, "]] [[") + "]]\n"}
		out = append(out, EpicLink{s.name, strings.Join(diff, " "), text})}}
return out }
```
[[EpicLink]] [[EpicSeg]] [[Has]] [[MdCode]] [[ReLinks]]
