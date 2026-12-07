```
// gidNew: концепту path — следующий Gid (рождение; clone — новый концепт, номер исходного заменяется); концепт темы — в reload: номер виден и в контексте
func (q *Medium) gidNew(path string) error {
g, err := q.gauss(q.gidMax+1, gidWidth)
if err != nil {return fmt.Errorf("Gid: %w", err)}
if err := q.gidPut(path, g); err != nil {return err}
q.gidMax++
if err := q.gidSave(); err != nil {return err}
if q.theme != "" && strings.HasPrefix(path, q.themaDir()+string(filepath.Separator)) {q.reload = append(q.reload, disp.ConceptName(path, ""))}; return nil }
```
[[ConceptName]] [[Gauss]] [[GidPut]] [[GidSave]] [[GidWidth]] [[Medium]] [[ThemaDir]]
