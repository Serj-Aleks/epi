```
// String: значение в канонический текст
func (v Value) String() string {
switch v.Kind {
case Array, Object, Expr:
	open := map[Kind]string{Array: "[", Object: "{", Expr: "("}[v.Kind]
	if len(v.Items) == 0 {return open + string(closing(v.Kind))}; return open + " " + Canon(v.Items) + " " + string(closing(v.Kind))
case String:
	return `"` + strEsc.Replace(v.Text) + `"`
case LongString: return "''" + v.Text + "''"
case Tag: return "<" + v.Text + ">"
case Binary16: return `#"` + v.Text + `"`
case Binary64: return `##"` + v.Text + `"`}; return v.Text }
```
[[Canon]] [[Closing]] [[Kind]] [[Value]] [[StrEsc]]