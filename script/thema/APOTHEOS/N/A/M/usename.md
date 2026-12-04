```
// useName: фрейм с телом — в списке интерпретировавших
func (in *Interp) useName(name string) {
for _, n := range in.Used {if n == name {return}}
in.Used = append(in.Used, name) }
```
[[Interp]]
