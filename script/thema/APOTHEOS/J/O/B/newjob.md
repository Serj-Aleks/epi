```
// newJob: задание — вопросы диспетчера (Ask, choose) уходят в браузер; перед вопросом на границе записи — снимок машины в pendens.uic (savePendens),
// вопрос из Go-кода (выбор, нечитаемое) — снимка нет; known — сколько нераспознанного было до задания
func (q *Medium) newJob(known int) *job {
r := &job{questions: make(chan ask), answers: make(chan string), done: make(chan []Turn, 1), known: known}
q.in.Ask = func(question string) bool {q.savePendens(r); r.questions <- ask{Text: question}; return <-r.answers == "y"}
q.choose = func(text string, opts []string) string {q.dropPendens(); r.questions <- ask{Text: text, Options: opts}; return <-r.answers}; return r }
```
[[Ask]] [[DropPendens]] [[Job]] [[Medium]] [[SavePendens]] [[Turn]]