```
// callCheck: ошибки вызова — в In не роли, значений больше ролей, у роли нет значения
func (in *Interp) callCheck(name string, ps *pset, inb *binding, roles, rkeys []string, args format.Value, es []format.Entry, pos int) error {
if ps.bad {return fmt.Errorf("%s.In : %s — в In имена ролей с прописной, а не значения; значение подаётся при вызове: %s [ … ]", name, format.Canon(inb.pred), name)}
if args.Kind == format.Array && len(args.Items) > len(roles) {return fmt.Errorf("%s: подано значений %d, ролей %d (%s.In : [ %s ])", name, len(args.Items), len(roles), name, strings.Join(roles, " "))}
for j, r := range roles {
	given := ps.held(rkeys[j]) != nil
	for _, e := range es {given = given || format.SameTerm(e.Key.Text, r)}
	for i := 0; i < pos && !given; i++ {given = rkeys[i] == rkeys[j]}
	if !given {return fmt.Errorf("%s: нет значения роли %s — подайте при вызове: %s [ %s ], или задайте по умолчанию: %s.%s : …", name, r, name, strings.Join(roles, " "), name, r)}}; return nil }
```
[[Binding]] [[Canon]] [[Entry]] [[Held]] [[Interp]] [[Kind]] [[Pset]] [[SameTerm]] [[Value]]
