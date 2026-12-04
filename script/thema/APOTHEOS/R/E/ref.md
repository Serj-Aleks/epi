```
// ref: ссылка ключа k на контекст e или связь b — Thema, гаусс-индекс; нет — ключа нет
func (w *snapper) ref(o *[]format.Value, k string, e *Env, b *binding) {
switch {
case e == w.root && e != nil: keyed(o, k, vterm(snapRoot))
case e != nil: keyed(o, k, vterm(w.gidx[w.eo+w.envs[e]]))
case b != nil: keyed(o, k, w.bref(b))}}
```
[[Binding]] [[Bref]] [[Env]] [[Keyed]] [[SnapPend]] [[Snapper]] [[Value]] [[Vterm]]