```
// nameTokens: слова имени концепта и его синонимов — список списков
func (q *Medium) nameTokens(p string) format.Value {
out := format.Value{Kind: format.Array, Items: []format.Value{q.tokens(disp.ConceptName(p, ""))}}
as := disp.ReadLink(p, "Alias")
for _, a := range as {out.Items = append(out.Items, q.tokens(a))}; return out }
```
[[ConceptName]] [[Kind]] [[Medium]] [[ReadLink]] [[Tokens]] [[Value]]