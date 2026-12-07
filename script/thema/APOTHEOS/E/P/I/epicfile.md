```
// epicFile: файл из концепта файла p (epicPath) — собранный текст, путь от папки script и части (чей код с какой строки; имя — как в трансклюзии, с прописной: со строчной — препозиция); кода в md нет — файл целиком в спутнике того же типа (favicon.svg — в svg); не концепт файла — rel пусто
func epicFile(idx map[string]string, p string) (string, string, []epicSeg, error) {
rel := epicPath(p)
if rel == "" {return "", "", nil, nil}
code, rest, ok := mdCode(p)
if !ok {
	sat := strings.TrimSuffix(p, ".uic") + path.Ext(rel)
	if b, err := arca.Read(sat); err == nil && path.Ext(rel) != ".md" {return string(b), rel, nil, nil}
	return "", rel, nil, fmt.Errorf("у концепта файла %s нет кода", disp.ConceptName(p, ""))}
own := disp.ConceptName(p, "")
parts, segs, line := []string(nil), []epicSeg(nil), 1
part := func(name, c string) {parts = append(parts, c); segs = append(segs, epicSeg{name, line}); line += strings.Count(c, "\n") + 1}
part(own, code)
block, in := []string(nil), false
for _, l := range strings.Split(rest, "\n") {
	if l == "```" {
		if in {part(own, strings.Join(block, "\n"))}
		block, in = nil, !in; continue}
	if in {block = append(block, l); continue}
	for _, m := range epicTranscl.FindAllStringSubmatch(l, -1) {
		cp := idx[strings.ToLower(m[1])]
		if cp == "" {return "", rel, nil, fmt.Errorf("нет концепта %s", m[1])}
		c, _, ok := mdCode(cp)
		if !ok {return "", rel, nil, fmt.Errorf("у концепта %s нет кода", m[1])}
		part(format.Capital(m[1]), c)}}
return strings.Join(parts, "\n") + "\n", rel, segs, nil }
```
[[Capital]] [[ConceptName]] [[EpicPath]] [[EpicSeg]] [[EpicTranscl]] [[MdCode]] [[Read]]
