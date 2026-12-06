```
// gidNum: номер гаусс-индекса g — Gid, номер версии (Gindx)
func (q *Medium) gidNum(g string) (int, error) {
v, err := q.core.Invoke("Gindx", []format.Value{{Kind: format.Literal, Text: "@none"}, {Kind: format.String, Text: g}}, q.cenv)
if err != nil {return 0, err}
if v.Kind != format.Integer {return 0, fmt.Errorf("не гаусс-индекс")}
return strconv.Atoi(v.Text) }
```
[[Invoke]] [[Kind]] [[Medium]] [[Value]]
