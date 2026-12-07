```
// retrC: retr Имя — версии концепта: «номер время сеанс имя — отметка» по порядку
func (q *Medium) retrC(arg format.Value) (format.Value, bool) {
if q.theme == "" || arg.Kind != format.Term {q.in.RawErr = fmt.Errorf("retr Имя"); return format.Value{}, false}
p := q.cidx[strings.ToLower(arg.Text)]
if p == "" {q.in.RawErr = fmt.Errorf("концепта %s в теме нет", arg.Text); return format.Value{}, false}
gid := setting(p, gidName)
var out []string
for _, v := range q.versList(q.versDir(gid)) {
	f := filepath.Join(q.versDir(gid), v, "versio.epi")
	get := func(k string) string {if x, ok := epiParam(f, k); ok && len(x) == 1 {return x[0].Text}; return ""}
	s := v + " " + get("Tempus") + " " + get("Seans") + " " + get("Nomen")
	if n := get("Nota"); n != "" {s += " — " + n}
	out = append(out, s)}
return strList(out), true }
```
[[EpiParam]] [[GidName]] [[Kind]] [[Medium]] [[Setting]] [[Strlist]] [[Value]] [[VersDir]] [[VersList]]
