```
// versC: vers Имя или vers [ Имя "отметка" ] — версия концепта сейчас, с отметкой автора; ответ — номер версии
func (q *Medium) versC(arg format.Value) (format.Value, bool) {
name, nota := arg, ""
if arg.Kind == format.Array && len(arg.Items) == 2 && arg.Items[1].Kind == format.String {name, nota = arg.Items[0], arg.Items[1].Text}
if q.theme == "" || name.Kind != format.Term {q.in.RawErr = fmt.Errorf("vers Имя или vers [ Имя \"отметка\" ]"); return format.Value{}, false}
p := q.cidx[strings.ToLower(name.Text)]
if p == "" {q.in.RawErr = fmt.Errorf("концепта %s в теме нет", name.Text); return format.Value{}, false}
v, err := q.versSnap(p, q.cur, nota, true)
if err != nil {q.in.RawErr = err; return format.Value{}, false}
return format.Value{Kind: format.String, Text: v}, true }
```
[[Kind]] [[Medium]] [[Value]] [[VersSnap]]
