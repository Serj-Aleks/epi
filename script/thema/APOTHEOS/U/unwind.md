```
// unwind: снять записи выше base; вызов фрейма, вошедший в тело, возвращает ячейки; fixer — глубина caveo
func (in *Interp) unwind(base int) {
for i := len(in.ks) - 1; i >= base; i-- {
	switch k := &in.ks[i]; {
	case k.op == opCall && k.ph > 0: in.exit(k)
	case k.op == opFixer: in.caveo--}}
clear(in.ks[base:]); in.ks = in.ks[:base] }
```
[[Exit]] [[Interp]] [[OpBlock]]
