```
// dict: словари концепта — концепты из его Defs, словарь — json-спутник «термин : определение» или «термин : [ определения ]» — системный фрейм Lemma
// (длинные термины раньше); Deep — первые литеры слова для нечёткого поиска (по умолчанию 3)
func (q *Medium) dict(name string) map[string]any {
p := q.conceptPath(name)
out := map[string]any{"deep": 3, "terms": []map[string]string{}}
if p == "" {return out}
if d, err := strconv.Atoi(setting(p, "Deep")); err == nil && d > 0 {out["deep"] = d}
l := format.Value{Kind: format.Array, Items: []format.Value{}}
for _, n := range settingList(p, "Defs") {if dp := q.conceptPath(n); dp != "" {l.Items = append(l.Items, strList([]string{q.satJson(dp), disp.ConceptName(dp, "")}))}}
v, err := q.core.Invoke("Lemma", []format.Value{l}, q.cenv)
if err != nil {log.Printf("Lemma: %v", err); return out}
terms := []map[string]string{}
for _, r := range v.Items {if len(r.Items) == 3 {terms = append(terms, map[string]string{"term": r.Items[0].Text, "def": r.Items[1].Text, "dict": r.Items[2].Text})}}
out["terms"] = terms; return out }
```
[[ConceptName]] [[ConceptPath]] [[Invoke]] [[Kind]] [[Medium]] [[SatJson]] [[Setting]] [[SettingList]] [[StrList]] [[Value]]