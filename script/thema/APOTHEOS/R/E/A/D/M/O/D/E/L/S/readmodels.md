```
// ReadModels: модели текста концепта по порядку — текст разбирается один раз; строка, не модель и не «Имя : значение», — тело прежней записи (legacy)
func ReadModels(b []byte) ([]Model, []string, error) {
vs, err := format.Parse(string(b))
if err != nil {return nil, nil, err}
var ms []Model
var legacy []string
at := map[string]int{}
for _, seg := range segments(vs) {
	if len(seg) > 0 && seg[0].Kind == format.Term {
		if m := slotKey.FindStringSubmatch(seg[0].Text); m != nil {
			i, ok := at[m[2]]
			if !ok {i = len(ms); at[m[2]] = i; ms = append(ms, Model{G: m[2]})}
			rest := append([]format.Value{}, seg[1:]...)
			if m[1] == "l" {ms[i].L, ms[i].lv = format.Canon(rest), rest} else {ms[i].R, ms[i].rv = format.Canon(rest), rest}
			continue}
		if len(seg) >= 2 && seg[1].Kind == format.Op && seg[1].Text == ":" && IsParam(seg[0].Text+" :") {
			rest := append([]format.Value{}, seg[2:]...)
			ms = append(ms, Model{L: seg[0].Text, lv: seg[:1:1], R: format.Canon(rest), rv: rest}); continue}}
	legacy = append(legacy, format.Canon(seg))}
for _, m := range ms {if m.L == "" {return nil, nil, fmt.Errorf("модель %s без левого слота", m.G)}}; return ms, legacy, nil }
```
[[Canon]] [[IsParam]] [[Kind]] [[Model]] [[Parse]] [[Segments]] [[SlotKey]] [[Value]]
