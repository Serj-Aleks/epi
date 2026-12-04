```
// kBlock: блок — одно значение — сразу операнд; Forma; модель с истинным левым слотом завершает блок, с ложным — дальше; иначе — последняя;
// ph: 0 — начало, 1 — очередная предикация (i), 2 — левый слот вычислен, 3 — результат Forma, 9 — значение блока в acc
func (in *Interp) kBlock(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
for {
	switch k.ph {
	case 0:
		if bn := k.bn; bn.one != nil {
			if err := in.step(); err != nil {return err}
			k.ph = 9
			if p, err := in.nodEval(bn.one, k.env, acc); err != nil || p {return err}
			k = &in.ks[ki]; continue}
		k.res, k.ph = none, 1
	case 1:
		if in.pendAt() {return nil}
		if k.i >= len(k.bn.preds) {in.pop(); *acc = k.res; return nil}
		pn := &k.bn.preds[k.i]
		if pn.cand != nil {
			cur, ok, err := in.formaNode(pn, k.env)
			if err != nil {return err}
			if k = &in.ks[ki]; ok {
				k.ph = 3
				if p, err := in.evalVals(cur, k.env, acc); err != nil || p {return err}
				k = &in.ks[ki]; continue}}
		if err := in.step(); err != nil {return err}
		if !pn.ok {in.unknown(pn.toks, "не распознана"+caseHint(pn.toks, k.env)); k = &in.ks[ki]; k.res = none; k.i++; continue}
		k.ph = 2
		if p, err := in.nodEval(pn.left, k.env, acc); err != nil || p {return err}
		k = &in.ks[ki]
	case 2:
		pn := &k.bn.preds[k.i]
		if pn.right == nil {k.res, k.ph = *acc, 1; k.i++; continue}
		switch acc.Text {
		case "@true":
			k.ph = 9
			if p, err := in.nodEval(pn.right, k.env, acc); err != nil || p {return err}
			k = &in.ks[ki]
		case "@false": k.res, k.ph = none, 1; k.i++
		default: return fmt.Errorf("строка %d: левый слот модели дал не флаг: %s", pn.toks[0].Line, *acc)}
	case 3: k.res, k.ph = *acc, 1; k.i++
	case 9: in.pop(); return nil}} }
```
[[CaseHint]] [[EvalVals]] [[FormaNode]] [[Interp]] [[NodEval]] [[None]] [[PendAt]] [[Pop]] [[Step]] [[Unknown]] [[Value]]
