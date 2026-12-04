```
// gauss: гаусс-индекс номера n длиной w (Gindx)
func (q *Medium) gauss(n, w int) (string, error) {
v, err := q.core.Invoke("Gindx", []format.Value{{Kind: format.Integer, Text: strconv.Itoa(n)}, {Kind: format.Literal, Text: "@none"}, {Kind: format.Integer, Text: strconv.Itoa(w)}}, q.cenv)
if err != nil {return "", err}
if v.Kind != format.String {return "", fmt.Errorf("Gindx: не индекс: %s", v)}; return v.Text, nil }
```
[[Invoke]] [[Kind]] [[Medium]] [[Value]]