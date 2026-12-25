```
// learn: ответ пополняет словарь — preposit, xdict, defnt: терм в словарь; preposit:п — определение через препозицию п (терм : п),
// сам терм — новая препозиция, тире — знак определения (defnt); thema:Имя — объект; numer:N — числительное (терм : N)
func (q *Medium) learn(w, answer string, d dicts) (string, string) {
switch answer {
case "preposit", "xdict", "defnt":
	if err := arca.WriteLines(q.dictFile(answer, w), nil); err != nil {return "", ""}; return answer, ""}
if t, ok := strings.CutPrefix(answer, "preposit:"); ok {
	switch t = strings.TrimSpace(t); {
	case t == "" || strings.ContainsAny(t, " \t"): return "", ""
	case strings.EqualFold(t, w): return q.learn(w, "preposit", d)
	case t == "—" || t == "–" || t == "-": return q.learn(w, "defnt", d)}
	if err := arca.WriteLines(q.dictFile("preposit", w), []string{w + " : " + t}); err != nil {return "", ""}; return "preposit", ""}
if name, ok := strings.CutPrefix(answer, "thema:"); ok && q.theme != "" {
	name = format.Capital(strings.TrimSpace(name))
	if q.learnName(q.themaDir(), w, name, d.obj) {q.indexConcepts(); return "thema", name}}
if n, ok := strings.CutPrefix(answer, "numer:"); ok {
	n = strings.TrimSpace(n)
	if vs, err := format.Parse(n); err != nil || len(vs) != 1 || vs[0].Kind != format.Integer && vs[0].Kind != format.Decimal {return "", ""}
	if err := arca.WriteLines(q.dictFile("numer", w), []string{w + " : " + n}); err != nil {return "", ""}; return "numer", n}; return "", "" }
```
[[Capital]] [[Dictfile]] [[Dicts]] [[Indexconcepts]] [[Kind]] [[Learnname]] [[Medium]] [[Parse]] [[Themadir]] [[Writelines]]