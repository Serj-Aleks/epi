```
// kRecur: цикл — элементы In по очереди в As, Corpus на каждом шаге; In — блок, число N (1…N) или имя, дающее то или другое; ответ — последнего шага;
// ph: 0 — начало, 1 — In вычислен, 2 — очередной шаг (i), 4 — элемент шага готов (( ) вычислен), 3 — Corpus шага выполнен
func (in *Interp) kRecur(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
n := k.rn
for {
	switch k.ph {
	case 0:
		k.ph = 1
		if p, err := in.nodEval(n.src, k.env, acc); err != nil || p {return err}
		k = &in.ks[ki]
	case 1:
		count := -1
		if f, integer, isNum := num(acc); isNum {
			if !integer || f < 0 || f > float64(in.Limit) {in.pop(); in.unknown(n.s.toks(), "— recur — In-число: целое от 0 до лимита шагов"); *acc = none; return nil}
			count = int(f)} else if acc.Kind != format.Array {in.pop(); in.unknown(n.s.toks(), "— recur — In должен быть блоком [ … ], числом или их именем"); *acc = none; return nil}
		k.va, k.cnt, k.res, k.ph = *acc, count, none, 2
	case 2:
		if k.cnt >= 0 && k.i < k.cnt {*acc = format.Value{Kind: format.Integer, Text: strconv.Itoa(k.i + 1)}} else if k.cnt < 0 && k.i < len(k.va.Items) {*acc = k.va.Items[k.i]} else {
			if n.zn != len(in.Frames) {n.zf, n.zn = in.FrameOf("zycle"), len(in.Frames)}
			in.use(n.zf); in.pop(); *acc = k.res; return nil}
		k.ph = 4
		if acc.Kind == format.Expr {if p, err := in.evalVals(acc.Items, k.env, acc); err != nil || p {return err}; k = &in.ks[ki]}
	case 4:
		if err := in.store(&n.as, *acc, nil, k.env); err != nil {return err}
		if err := in.step(); err != nil {return err}
		k.ph = 3
		in.pushBlock(n.body, k.env); return nil
	case 3: k.res, k.ph = *acc, 2; k.i++}} }
```
[[EvalVals]] [[FrameOf]] [[Interp]] [[Kind]] [[NodEval]] [[None]] [[Num]] [[Pop]] [[PushBlock]] [[Step]] [[Store]] [[Toks]] [[Unknown]] [[Use]] [[Value]]
