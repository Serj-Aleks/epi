```
// readPred: предикация из части seg — ровно одна, иначе не распознана
func readPred(seg []format.Value, raw map[string]func(format.Value) (format.Value, bool)) pred {
r := reader{vs: seg, raw: raw}
p := pred{toks: seg}
var i int
p.left, i = r.readSlot(0)
p.ok = p.left.ok
if p.ok && i < len(seg) && isModel(seg[i]) {
	p.right, i = r.readSlot(i + 1)
	p.ok = p.right.ok}
if i != len(seg) {p.ok = false}; return p }
```
[[Ismodel]] [[Pred]] [[Reader]] [[Readslot]] [[Value]]