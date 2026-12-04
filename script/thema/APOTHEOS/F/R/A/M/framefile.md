```
// frameFile: файл name в классе lexic/<theme> — поток предикаций .epi
func (q *Medium) frameFile(theme, name string) string {return q.epiPath(filepath.Join(q.dir, "lexic", theme), name) }
```
[[EpiPath]] [[Medium]]