```
// chainOK: цели цепочки — непусто, каждая — имя фрейма с прописной или препозиция
func chainOK(ts []format.Value) bool {
for _, t := range ts {if !isPrepTok(t) && (t.Kind != format.Term || format.IsPrepTerm(t.Text)) {return false}}; return len(ts) > 0 }
```
[[IsPrepTerm]] [[IsPrepTok]] [[Kind]] [[Value]]
