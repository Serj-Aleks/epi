```
// children: дочерние концепта — обратный список Taxon, только существующие, в алфавите темы; taxon — дочерний сам таксон (задан Rank);
// tabs — порядок вкладок: сначала по I-sort — системный фрейм Dispos, остальные в алфавите темы
func (q *Medium) children(name string, tabs bool) []map[string]any {
p := q.conceptPath(name)
if p == "" {return []map[string]any{}}
inv := q.invOf("Taxon", disp.ConceptName(p, ""))
out := []map[string]any{}
for _, n := range inv {if c := q.conceptPath(n); c != "" {out = append(out, map[string]any{"name": disp.ConceptName(c, ""), "taxon": setting(c, "Rank") != ""})}}
sort.SliceStable(out, func(i, j int) bool {return q.aLess(out[i]["name"].(string), out[j]["name"].(string))})
if !tabs {return out}
ns, by := []string{}, map[string]map[string]any{}
for _, c := range out {n := c["name"].(string); ns = append(ns, n); by[n] = c}
v, err := q.core.Invoke("Dispos", []format.Value{strList(ns), strList(settingList(p, "I-sort"))}, q.cenv)
if err != nil {log.Printf("Dispos: %v", err); return out}
res := []map[string]any{}
for _, x := range v.Items {if c := by[x.Text]; c != nil {res = append(res, c)}}; return res }
```
[[ALess]] [[ConceptName]] [[ConceptPath]] [[InvOf]] [[Invoke]] [[Medium]] [[Setting]] [[SettingList]] [[StrList]] [[Value]]