```
// argum: аргумент вызова номер i — ключ и предикация: сначала «Ключ : …», затем позиционные по ролям In
func (k *kont) argum(ps *pset) (string, []format.Value) {
if k.i < len(k.es) {e := k.es[k.i]; return format.Key(e.Key.Text), e.Value}
r := k.i - len(k.es)
_, rkeys := ps.rolesOf(ps.held("In")); return rkeys[r], k.va.Items[r : r+1] }
```
[[Held]] [[Key]] [[Kont]] [[Pset]] [[RolesOf]] [[Value]]