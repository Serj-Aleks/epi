```
// statePath, saveState, loadState: state.epi — тема и сеанс, где автор остановился; Pendens — вопрос, ждущий ответа: [ "предикация и оставшиеся в строке" "вопрос" ]
func (q *Medium) statePath() string {return filepath.Join(q.dir, "state.epi") }
```
[[Medium]]