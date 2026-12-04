```
// store: в параметр узла n — готовое значение v (pred — nil) или живая формула pred; фрейма нет — появляется; пишется в свой фрейм, не в синоним; номер ячейки запомнен;
// связь в ячейке переписывается на месте, если она не сохранена (kept), в ней не было значения, разбираемого в узлы (solid), и запись не идёт в файл (OnParam)
func (in *Interp) store(n *defNode, v format.Value, pred []format.Value, env *Env) error {
if !n.field {in.unknown(n.s.toks(), "— параметр пишется «Фрейм.Параметр», оба с прописной буквы"); return nil}
fb := lookup(&n.l, n.fk, env)
if fb == nil {
	fb = &binding{env: env}
	env.set(n.frame, fb)}
ps := fb.ps()
if ps != n.ps {n.ps, n.i = ps, ps.cellNo(n.pk)}
for len(ps.cells) <= n.i {ps.cells = append(ps.cells, nil)}
c, file := ps.cells[n.i], in.OnParam != nil && fb.depth == 0
if c == nil || c.kept || c.solid || file || (pred == nil && !datum(v)) {c = &binding{}; ps.cells[n.i] = c}
c.env = env
if pred == nil {c.one[0], c.pred, c.solid = v, c.one[:], !datum(v)} else {c.pred = pred}
if file {return in.OnParam(n.frame, n.param, c.pred)}; return nil }
```
[[Binding]] [[CellNo]] [[Datum]] [[DefNode]] [[Env]] [[Interp]] [[Lookup]] [[Ps]] [[Set]] [[Toks]] [[Unknown]] [[Value]]
