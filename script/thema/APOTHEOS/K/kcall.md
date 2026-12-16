```
// kCall: вызов фрейма (call) по частям; ph: 0 — вход (проверка, роли, ячейки), 1 — очередной аргумент (i), 6 — аргумент ( ) вычислен,
// 2 — тело выполнено, 3 — Ex-термин вычислен, 4 — очередное имя Ex-блока (i), 5 — оно вычислено; выход — exit
func (in *Interp) kCall(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
frame := k.fr
ps := frame.ps()
for {
	switch k.ph {
	case 0:
		inb := ps.held("In")
		roles, rkeys := ps.rolesOf(inb)
		es, pos := k.va.Entries(), 0
		if k.va.Kind == format.Array {pos = min(len(k.va.Items), len(roles))}
		if err := in.callCheck(k.name, ps, inb, roles, rkeys, k.va, es, pos); err != nil {return err}
		k.inst = NewEnv(frame.env)
		for j := range roles {if pb := ps.held(rkeys[j]); pb != nil {pb.kept = true; k.inst.place(rkeys[j], pb)}}
		if inb != nil || ps.held("Ex") != nil {
			k.local, k.mark, k.cnt = true, len(in.stack), len(ps.cells)
			in.stack = append(in.stack, ps.cells...)
			for _, c := range ps.cells {if c != nil {c.kept = true}}
			frame.depth++}
		k.es, k.bs, k.ph = es, make([]binding, len(es)+pos), 1
	case 1, 6:
		if k.i < len(k.bs) {
			key, val := k.argum(ps)
			b := &k.bs[k.i]
			b.pred, b.env, b.kept = val, k.env, true
			if k.ph == 6 {b.one[0] = *acc; b.pred = b.one[:]} else if len(val) == 1 && val[0].Kind == format.Expr {
				k.ph = 6
				if p, err := in.nodEval(in.operandOf(val, false), k.env, acc); err != nil || p {return err}
				k = &in.ks[ki]; continue}
			if !k.local && !slices.Contains(k.keep, key) {o := ps.held(key); if o != nil {o.kept = true}; k.keep, k.olds = append(k.keep, key), append(k.olds, o)}
			k.inst.place(key, b); ps.fill(key, b)
			k.i, k.ph = k.i+1, 1; continue}
		if err := in.step(); err != nil {return err}
		k.ph, in.vacant = 2, false
		if p, err := in.evalVals(frame.pred[0].Items, k.inst, acc); err != nil || p {return err}
		k = &in.ks[ki]
	case 2:
		k.vacant = in.vacant
		if pb := ps.held("Ex"); pb != nil && len(pb.pred) == 1 && pb.pred[0].Kind == format.Term {
			xb := ps.held(format.Key(pb.pred[0].Text))
			if xb == nil {*acc = none; in.exit(k); in.pop(); return nil}
			k.ph = 3
			if p, err := in.evalVals(xb.pred, xb.env, acc); err != nil || p {return err}
			k = &in.ks[ki]; continue}
		if roleNames(frame, "Ex") == nil {in.exit(k); in.pop(); return nil}
		k.res, k.i, k.ph = format.Value{Kind: format.Object, Items: []format.Value{}}, 0, 4
	case 3: in.exit(k); in.pop(); return nil
	case 4, 5:
		ex := roleNames(frame, "Ex")
		if k.ph == 5 {k.res.Items = append(k.res.Items, format.Value{Kind: format.Term, Text: ex[k.i]}, format.Value{Kind: format.Op, Text: ":"}, *acc); k.i, k.ph = k.i+1, 4}
		if k.i >= len(ex) {*acc = k.res; in.exit(k); in.pop(); return nil}
		k.ph = 5
		if pb := ps.held(format.Key(ex[k.i])); pb == nil {*acc = none} else if p, err := in.evalVals(pb.pred, pb.env, acc); err != nil || p {return err}
		k = &in.ks[ki]}} }
```
[[Argum]] [[Binding]] [[CallCheck]] [[Entries]] [[EvalVals]] [[Exit]] [[Fill]] [[Held]] [[Interp]] [[Key]] [[Kind]] [[NewEnv]] [[NodEval]] [[None]] [[OperandOf]] [[Place]] [[Pop]] [[Ps]] [[RoleNames]] [[RolesOf]] [[Step]] [[Value]]
