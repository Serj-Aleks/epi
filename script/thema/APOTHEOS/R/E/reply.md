```
// Reply — ответ сервера: шаг завершён (Turn) или диспетчер спрашивает
type Reply struct {
	Turns    []Turn `json:"turns,omitempty"`
	Question string   `json:"question,omitempty"`
	Options  []string `json:"options,omitempty"`} // варианты ответа на вопрос с выбором
```
[[Turn]]