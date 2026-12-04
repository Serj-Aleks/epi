```
// use: фрейм в списке интерпретировавших
func (in *Interp) use(f *Frame) {
for _, n := range in.Used {if n == f.Name {return}}
in.Used = append(in.Used, f.Name) }
```
[[Frame]] [[Interp]]