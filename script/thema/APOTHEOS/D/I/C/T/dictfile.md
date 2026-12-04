```
// dictFile: слово в словаре класса lexic/<класс> — поток предикаций .epi, путь из букв, как у концептов
func (q *Medium) dictFile(class, word string) string { return q.epiPath(filepath.Join(q.dir, "lexic", class), word) }
```
[[EpiPath]] [[Medium]]