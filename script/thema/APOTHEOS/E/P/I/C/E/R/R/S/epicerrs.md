```
// epicErrs: вывод go с ошибкой — строки «файл:строка: сообщение» переводятся в «Концепт, строка N: сообщение» по частям сборки segs (тесты пишут файл без папки); таких нет — последние строки вывода;
// второй ответ — те же ошибки по концептам (ключ — имя строчными, «шаг, строка N: сообщение») для карточки
func epicErrs(step, text string, segs map[string][]epicSeg) ([]string, map[string][]string) {
var out, raw []string
by := map[string][]string{}
for _, l := range strings.Split(strings.TrimSpace(text), "\n") {
	raw = append(raw, l)
	m := reGoErr.FindStringSubmatch(l)
	if m == nil {continue}
	rel := m[1]
	if _, ok := segs[rel]; !ok {for k := range segs {if strings.HasSuffix(k, "/"+rel) {rel = k}}}
	n, _ := strconv.Atoi(m[2])
	name, from := "", 0
	for _, s := range segs[rel] {if s.from <= n {name, from = s.name, s.from}}
	if name == "" {out = append(out, step+": "+rel+":"+m[2]+": "+m[3]); continue}
	out = append(out, fmt.Sprintf("%s: %s, строка %d: %s", step, name, n-from+1, m[3]))
	by[strings.ToLower(name)] = append(by[strings.ToLower(name)], fmt.Sprintf("%s, строка %d: %s", step, n-from+1, m[3]))}
if len(out) > 0 {return out, by}
if len(raw) > 10 {raw = raw[len(raw)-10:]}
for i := range raw {raw[i] = step + ": " + raw[i]}; return raw, by }
```
[[EpicSeg]] [[ReGoErr]]
