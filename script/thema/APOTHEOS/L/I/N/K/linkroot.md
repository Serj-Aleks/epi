```
// linkRoot: где цели связи — Taxon, Links, Attrib, Preposit в теме; Radix — в теме, если есть, иначе в lexic
func (q *Medium) linkRoot(param string) (string, bool) {
switch format.Key(param) {
case "Taxon", "Links", "Attrib", "Preposit", "Defs", "I-process": return q.themaDir(), true
case "Radix": return filepath.Join(q.dir, "lexic", "radix"), true}; return "", false }
```
[[Key]] [[Medium]] [[ThemaDir]]