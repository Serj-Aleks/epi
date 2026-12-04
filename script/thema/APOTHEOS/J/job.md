```
// job: интерпретация в отдельной горутине — вопросы в браузер, ответы, итог; rest — предикация в работе и оставшиеся в строке
type job struct {
	questions chan ask
	answers   chan string // «y», «n» или выбранный вариант
	done      chan []Turn
	rest      []string // предикация, на которой задание, и оставшиеся в строке
	turns     []Turn
	known     int}     // сколько нераспознанного было до задания
```
[[Ask]] [[Turn]]