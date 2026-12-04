```
// New: среда с фреймами-интерпретаторами (имена — пять литер)
func New(limit int, ask func(string) bool) *Interp {
in := &Interp{Frames: baseFrames(), Limit: limit, Ask: ask, allowed: limit}
in.Frames = append(in.Frames, in.scrinFrame()); return in }
```
[[Baseframes]] [[Interp]] [[Scrinframe]]