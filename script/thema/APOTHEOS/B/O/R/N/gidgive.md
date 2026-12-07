```
// gidGive: концепту path темы theme без Gid (пришёл апдейтом или архивом) — номер из реестра темы prtcl/gid.epi по имени; нет — из истории темы (gidHist): папка с позднейшей
// версией под его именем, если последнее имя в ней — его или концепта с последним именем в теме нет; иначе следующий (gidNew); hist — реестр и история тем, прочитанные при загрузке
func (q *Medium) gidGive(path, theme string, hist map[string][3]map[string]string) error {
h, ok := hist[theme]
if !ok {
	by, last, err := q.gidHist(theme)
	if err != nil {return err}
	reg := map[string]string{}
	if b, err := arca.Read(q.gidFile(theme)); err == nil {for _, vs := range disp.EpiLines(b) {if isEpiParam(vs) && len(vs) == 3 {reg[strings.ToLower(vs[0].Text)] = vs[2].Text}}}
	h = [3]map[string]string{by, last, reg}; hist[theme] = h}
n := strings.ToLower(disp.ConceptName(path, ""))
if g := h[2][n]; g != "" {
	if err := q.gidPut(path, g); err != nil {return err}
	log.Printf("Gid %s: %s — из реестра", g, disp.ConceptName(path, "")); return nil}
if g := h[0][n]; g != "" {
	idx := q.cidx
	if theme != q.theme {idx = arca.ThemeIndex(filepath.Join(q.themaRoot(), theme))}
	if l := h[1][g]; l == n || idx[l] == "" {
		if err := q.gidPut(path, g); err != nil {return err}
		h[1][g] = n; log.Printf("Gid %s: %s — из истории", g, disp.ConceptName(path, "")); return nil}}
if err := q.gidNew(path); err != nil {return err}
log.Printf("Gid %s: %s — выдан", setting(path, gidName), disp.ConceptName(path, "")); return nil }
```
[[ConceptName]] [[EpiLines]] [[GidFile]] [[GidHist]] [[GidName]] [[GidNew]] [[GidPut]] [[IsEpiParam]] [[Medium]] [[Read]] [[Setting]] [[ThemaRoot]] [[ThemeIndex]]
