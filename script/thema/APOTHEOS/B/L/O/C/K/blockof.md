```
// blockOf: блок, разобранный в узлы, — один раз на блок (ключ — начало и длина); больше 10000 блоков — память сбрасывается
func (in *Interp) blockOf(vs []format.Value) *blockNode {
if len(vs) == 0 {return &blockNode{}}
k := blockKey{&vs[0], len(vs)}
if bn, ok := in.nodi[k]; ok {return bn}
bn := &blockNode{vs: vs}
if len(vs) == 1 && vs[0].Kind != format.Op && !isPrepTok(vs[0]) {bn.one = in.operandOf(vs, false)} else {
	for _, seg := range segments(vs) {
		p := readPred(seg, in.Raw)
		pn := predNode{seg: seg, toks: p.toks, ok: p.ok}
		for _, t := range seg {if t.Kind == format.Term && format.IsPrepTerm(t.Text) && in.Raw[t.Text] == nil {pn.cand = append(pn.cand, t.Text)}}
		if p.ok {
			pn.left = in.slotOf(p.left, false)
			if p.right != nil {pn.right = in.slotOf(p.right, true)}}
		bn.preds = append(bn.preds, pn)}}
if in.nodi == nil || len(in.nodi) > 10000 {in.nodi = map[blockKey]*blockNode{}}
in.nodi[k] = bn; return bn }
```
[[BlockKey]] [[BlockNode]] [[Interp]] [[IsPrepTerm]] [[IsPrepTok]] [[Kind]] [[OperandOf]] [[PredNode]] [[ReadPred]] [[Segments]] [[SlotOf]] [[Value]]
