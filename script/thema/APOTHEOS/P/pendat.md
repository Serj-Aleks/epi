```
// pendAt: есть отложенный вопрос этого уровня машины (nest)
func (in *Interp) pendAt() bool { return len(in.pends) > 0 && in.pends[len(in.pends)-1].lvl == in.nest }
```
[[Interp]]