```
// epicLinksJS: связи концептов кода js по собранным файлам files и частям segs — имя верхнего уровня (первое объявление в коде концепта) — концепт;
// концепт → концепты, чьи имена встречаются в его коде (не в строках и комментариях, не после точки, не объявленные в нём самом и не его параметры); ключ — имя концепта строчными
func epicLinksJS(files map[string]string, segs map[string][]epicSeg) map[string][]string {
decl, body := map[string]string{}, map[string][]string{}
for rel, text := range files {
	if !strings.HasSuffix(rel, ".js") {continue}
	ls, ss := strings.Split(jsCode(text), "\n"), segs[rel]
	for i, s := range ss {
		end := len(ls)
		if i+1 < len(ss) {end = ss[i+1].from - 1}
		if s.from-1 >= end || s.from < 1 {continue}
		part := ls[s.from-1 : end]
		body[s.name] = append(body[s.name], part...)
		if i == 0 {continue}
		for _, l := range part {if strings.TrimSpace(l) == "" {continue}; if m := reJsDecl.FindStringSubmatch(l); m != nil {decl[m[1]] = s.name}; break}}}
out := map[string][]string{}
for name, ls := range body {
	own := map[string]bool{}
	first := true
	for _, l := range ls {
		if strings.TrimSpace(l) == "" {continue}
		if first {first = false; if m := reJsParams.FindStringSubmatch(l); m != nil {for _, w := range reJsName.FindAllString(m[1], -1) {own[w] = true}}; continue}
		for _, m := range reJsDecl.FindAllStringSubmatch(l, -1) {own[m[1]] = true}}
	seen := map[string]bool{}
	for _, l := range ls {
		for _, loc := range reJsName.FindAllStringIndex(l, -1) {
			if loc[0] > 0 && l[loc[0]-1] == '.' {continue}
			w := l[loc[0]:loc[1]]
			to, ok := decl[w]
			if !ok || own[w] || format.SameTerm(to, name) || seen[strings.ToLower(to)] {continue}
			seen[strings.ToLower(to)] = true
			out[strings.ToLower(name)] = append(out[strings.ToLower(name)], to)}}
	k := strings.ToLower(name)
	sort.Slice(out[k], func(i, j int) bool {return strings.ToLower(out[k][i]) < strings.ToLower(out[k][j])})}
return out }
```
[[EpicSeg]] [[JsCode]] [[ReJsDecl]] [[ReJsName]] [[ReJsParams]] [[SameTerm]]
