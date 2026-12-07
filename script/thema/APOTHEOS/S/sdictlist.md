```
// sdictList: системные фреймы и интерпретаторы (имя со строчной, как пишется) для карточки темы — имя, картинка, число параметров, спутники; в алфавите темы
func (q *Medium) sdictList() []map[string]string {
out := []map[string]string{}
arca.Walk(filepath.Join(q.dir, "sdict"), func(p string, d os.DirEntry, err error) error {
	if err != nil || d.IsDir() || !strings.HasSuffix(p, ".uic") {return nil}
	name, np, sats := q.sdictName(p), 0, []string{}
	if b, err := arca.Read(p); err == nil {ls, _ := disp.ConceptLines(b); for _, l := range ls {if disp.IsParam(l) {np++}}}
	for _, t := range satTypes {if arca.Exists(strings.TrimSuffix(p, ".uic") + "." + t) {sats = append(sats, t)}}
	r := map[string]string{"name": name, "params": strconv.Itoa(np), "sats": strings.Join(sats, " ")}
	if q.iconFile(name, true) != "" {r["icon"] = "/api/icon?sys=1&name=" + name}
	out = append(out, r); return nil})
sort.Slice(out, func(i, j int) bool {return q.aLess(out[i]["name"], out[j]["name"])}); return out }
```
[[ALess]] [[ConceptLines]] [[Exists]] [[IconFile]] [[IsParam]] [[Medium]] [[Read]] [[SatTypes]] [[Sdictname]] [[Walk]]
