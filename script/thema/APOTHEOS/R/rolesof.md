```
// rolesOf: роли In и их ключи — читаются заново, когда связь In другая; bad — в In не имя роли
func (p *pset) rolesOf(inb *binding) ([]string, []string) {
if inb == p.inB {return p.roles, p.rkeys}
p.inB, p.roles, p.rkeys, p.bad = inb, nil, nil, false
for _, v := range inb.pred {its := []format.Value{v}; if v.Kind == format.Array {its = v.Items}
	for _, t := range its {
		if r := []rune(t.Text); t.Kind != format.Term || len(r) == 0 || !unicode.IsUpper(r[0]) {p.bad = true}
		if t.Kind == format.Term {p.roles, p.rkeys = append(p.roles, t.Text), append(p.rkeys, format.Key(t.Text))}}}; return p.roles, p.rkeys }
```
[[Binding]] [[Key]] [[Kind]] [[Pset]] [[Value]]
