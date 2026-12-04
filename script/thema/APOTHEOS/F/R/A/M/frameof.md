```
// FrameOf: фрейм-интерпретатор по имени
func (in *Interp) FrameOf(name string) *Frame {
for _, f := range in.Frames {if f.Name == name {return f}}; return nil }
```
[[Frame]] [[Interp]]