```
// replaceRefs: имя old → name во всех концептах темы (all — всех тем) и лексикона корней (radix) — в значениях refKeys,
// ссылках и трансклюзиях текстовых спутников
func (q *Medium) replaceRefs(old, name string, all bool) error {
swap := func(s string) string {return reToken.ReplaceAllStringFunc(s, func(t string) string {if format.SameTerm(t, old) {return name}; return t})}
mark := func(s string) string {return reRefMark.ReplaceAllStringFunc(s, func(m string) string {
	sub := reRefMark.FindStringSubmatch(m)
	if format.SameTerm(strings.TrimSpace(sub[2]), old) && (sub[1] == "[[") == (sub[3] == "]]") {return sub[1] + name + sub[3]}; return m})}
roots := []string{q.themaDir(), filepath.Join(q.dir, "lexic", "radix")}
if ts, _ := q.themes(); all {roots = roots[1:]; for _, t := range ts {roots = append(roots, filepath.Join(q.themaRoot(), t))}}
for _, r := range roots {
	err := filepath.WalkDir(r, func(path string, d os.DirEntry, err error) error {
		if err != nil {return nil}
		if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
		if d.IsDir() || !strings.HasSuffix(path, ".uic") {return nil}
		b, err := os.ReadFile(path)
		if err != nil {return err}
		lines, err := conceptLines(b)
		if err != nil {return nil}
		changed := false
		for i, l := range lines {
			if !disp.IsParam(l) || !has(refKeys, disp.LineKey(l)) {continue}
			k := strings.Index(l, ":")
			if v := l[:k] + swap(l[k:]); v != l {lines[i], changed = dedupe(v), true}}
		if changed {if err := q.writeParamLines(path, lines); err != nil {return err}}
		for _, t := range qwestTypes {
			sp := strings.TrimSuffix(path, ".uic") + "." + t
			sb, err := os.ReadFile(sp)
			if err != nil {continue}
			if v := mark(string(sb)); v != string(sb) {if err := os.WriteFile(sp, []byte(v), 0644); err != nil {return err}}}; return nil})
	if err != nil {return err}}; return nil }
```
[[ConceptLines]] [[Dedupe]] [[Has]] [[IsParam]] [[LineKey]] [[Medium]] [[QwestTypes]] [[RefKeys]] [[ReRefMark]] [[ReToken]] [[SameTerm]] [[ThemaDir]] [[ThemaRoot]] [[Themes]] [[WriteParamLines]]
