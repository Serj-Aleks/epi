```
// loopAt: loop, значение последней выполненной записи — acc (продолжение после снимка — Contin)
func (in *Interp) loopAt(base int, acc format.Value) (format.Value, error) {
in.nest++
defer func() {for in.pendAt() {in.pends = in.pends[:len(in.pends)-1]}; in.nest--}()
for {
	err, pan := in.motor(base, &acc)
	if err == nil && pan == nil {return acc, nil}
	f := len(in.ks) - 1
	for f >= base && in.ks[f].op != opFixer {f--}
	var stop Stopped
	msg := ""
	if pan != nil {
		c, ok := pan.(caught)
		if !ok || f < base {in.unwind(base); panic(pan)}
		msg = c.msg} else {
		if f < base || errors.As(err, &stop) {in.unwind(base); return none, err}
		msg = err.Error()}
	in.unwind(f + 1)
	in.caveo--
	in.pop()
	acc = format.Value{Kind: format.Array, Items: []format.Value{none, {Kind: format.String, Text: msg}}}} }
```
[[Caught]] [[Interp]] [[Kind]] [[Motor]] [[None]] [[OpBlock]] [[PendAt]] [[Pop]] [[Stopped]] [[Unwind]] [[Value]]
