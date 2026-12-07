```
// gidGive: концепту path темы theme без Gid (пришёл апдейтом или архивом) — номер из истории темы (gidHist): папка с позднейшей версией под его именем,
// если последнее имя в ней — его или концепта с последним именем в теме нет; иначе следующий (gidNew); hist — история тем, прочитанная при загрузке
func (q *Medium) gidGive(path, theme string, hist map[string][2]map[string]string) error {
h, ok := hist[theme]
if !ok {
	by, last, err := q.gidHist(theme)
	if err != nil {return err}
	h = [2]map[string]string{by, last}; hist[theme] = h}
n := strings.ToLower(disp.ConceptName(path, ""))
if g := h[0][n]; g != "" {
	idx := q.cidx
	if theme != q.theme {idx = arca.ThemeIndex(filepath.Join(q.themaRoot(), theme))}
	if l := h[1][g]; l == n || idx[l] == "" {
		if err := q.gidPut(path, g); err != nil {return err}
		h[1][g] = n; log.Printf("Gid %s: %s — из истории", g, disp.ConceptName(path, "")); return nil}}
if err := q.gidNew(path); err != nil {return err}
log.Printf("Gid %s: %s — выдан", setting(path, gidName), disp.ConceptName(path, "")); return nil }
```
[[ConceptName]] [[GidHist]] [[GidName]] [[GidNew]] [[GidPut]] [[Medium]] [[Setting]] [[ThemaRoot]] [[ThemeIndex]]
