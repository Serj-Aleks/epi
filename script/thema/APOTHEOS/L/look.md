```
// look: запомненный поиск имени — найденная связь, пока версия определений та же и поиск начат с того же контекста
type look struct {
	ver  uint64
	from *Env
	b    *binding}
```
[[Binding]] [[Env]]