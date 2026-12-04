```
// predNode: предикация — левый и правый слоты модели; cand — препозиции-термы, у которых может не быть интерпретатора (тогда — Forma);
// kn — число фреймов, при котором у всех cand интерпретатор есть (formaNode)
type predNode struct {
	seg, toks   []format.Value
	cand        []string
	kn          int
	ok          bool
	left, right nodus}
```
[[Nodus]] [[Value]]