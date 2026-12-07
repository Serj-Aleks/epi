```
// qwestIn: найденные концепты указателя idx темы theme — taxon и rank (концепт с Rank), число параметров, спутники; нет — пустой список
func (q *Medium) qwestIn(idx map[string]string, theme, query string) []map[string]string {
ts := qterms(query)
out := []map[string]string{}
for k, p := range idx {
	name := disp.ConceptName(p, "")
	alias := disp.ReadLink(p, "Alias")
	head := strings.ToLower(name + " " + strings.Join(alias, " "))
	ct := strings.ToLower(setting(p, "Content"))
	types := append([]string{}, qwestTypes...)
	if format.Has(types, ct) {types = append([]string{ct}, format.Without(types, ct)...)}
	texts := map[string]string{}
	ok, hit, typ := true, "", ""
	for _, t := range ts {
		if strings.Contains(head, t) {continue}
		found := false
		for _, ty := range types {
			if _, read := texts[ty]; !read {b, _ := arca.Read(strings.TrimSuffix(p, ".uic") + "." + ty); texts[ty] = qtext(string(b))}
			if low := strings.ToLower(texts[ty]); strings.Contains(low, t) {found = true; if hit == "" {hit, typ = excerpt(texts[ty], low, t), ty}; break}}
		if !found {ok = false; break}}
	if !ok {continue}
	r := map[string]string{"name": name, "key": k, "excerpt": hit, "type": typ, "theme": theme}
	if rk := setting(p, "Rank"); rk != "" {r["taxon"], r["rank"] = "1", rk}
	np, sats := 0, []string{}
	if b, err := arca.Read(p); err == nil {ls, _ := disp.ConceptLines(b); for _, l := range ls {if disp.IsParam(l) {np++}}}
	for _, t := range satTypes {if arca.Exists(strings.TrimSuffix(p, ".uic") + "." + t) {sats = append(sats, t)}}
	r["params"], r["sats"] = strconv.Itoa(np), strings.Join(sats, " ")
	if theme == q.theme && q.iconFile(name, false) != "" {r["icon"] = "/api/icon?name=" + name} else if theme != q.theme {r["icon"] = "/api/icon?name=" + name + "&theme=" + theme}
	out = append(out, r)}
sort.Slice(out, func(i, j int) bool {return q.aLess(out[i]["name"], out[j]["name"])}); return out }
```
[[ALess]] [[ConceptLines]] [[ConceptName]] [[Excerpt]] [[Exists]] [[Has]] [[IconFile]] [[IsParam]] [[Medium]] [[Qterms]] [[Qtext]] [[QwestTypes]] [[Read]] [[ReadLink]] [[SatTypes]] [[Setting]] [[Without]]
