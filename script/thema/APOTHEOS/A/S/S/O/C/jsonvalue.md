```
// jsonValue: текст json в значение — объект с порядком пар, массив, строка, число, true и false — @true и @false, null — @none
func jsonValue(d *json.Decoder) (format.Value, error) {
t, err := d.Token()
if err != nil {return none, err}
switch x := t.(type) {
case json.Delim:
	if x == '[' {
		out := format.Value{Kind: format.Array, Items: []format.Value{}}
		for d.More() {v, err := jsonValue(d); if err != nil {return none, err}; out.Items = append(out.Items, v)}
		_, err := d.Token(); return out, err}
	out := format.Value{Kind: format.Object, Items: []format.Value{}}
	for d.More() {
		kt, err := d.Token()
		if err != nil {return none, err}
		k := kt.(string)
		v, err := jsonValue(d)
		if err != nil {return none, err}
		out.Items = append(out.Items, clavis(k), format.Value{Kind: format.Op, Text: ":"}, v)}
	_, err := d.Token(); return out, err
case string: return format.Value{Kind: format.String, Text: x}, nil
case json.Number:
	if _, err := x.Int64(); err == nil {return format.Value{Kind: format.Integer, Text: x.String()}, nil}; return format.Value{Kind: format.Decimal, Text: x.String()}, nil
case bool: return flag(x), nil}; return none, nil }
```
[[Clavis]] [[Flag]] [[Kind]] [[None]] [[Value]]
