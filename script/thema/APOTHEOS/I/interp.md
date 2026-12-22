```
// Interp: среда интерпретации
type Interp struct {
	prepIdx map[string][]kernRef // препозиция → цепочка интерпретаторов с фреймами, по порядку фреймов (prepOf, prepAll)
	prepN   int                // число фреймов при построении prepIdx
	nodi   map[blockKey]*blockNode // блоки, разобранные в узлы (nodus.go)
	stack  []*binding // ячейки фреймов, сохранённые на время вызова (call)
	ks     []kont         // стек выполнения (machn.go)
	vals   []format.Value // операнды препозиции на время её интерпретатора (prepNode): указатели без выделения памяти
	Frames []*Frame // фреймы-интерпретаторы препозиций
	Used   []string // фреймы, интерпретировавшие последнюю Run
	// OnParam: «Фрейм.Параметр : …» записано (фреймы автора сохраняются в теме); ошибка — ответ предикации
	OnParam func(frame, param string, pred []format.Value) error
	// OnPrepDef: «имя : препозиция» записано (определения препозиций — системный лексикон)
	OnPrepDef func(name, target string)
	// OnFrame: «Фрейм : [ … ]» — тело фрейма записано (импликации концепта)
	OnFrame func(name string, body []format.Value)
	// Raw: препозиции ядра, получающие операнд без вычисления (nexus Цвет — имя концепта)
	Raw map[string]func(arg format.Value) (format.Value, bool)
	RawErr error // причина отказа Raw и препозиции ядра: ответ — ошибка, а не «не распознана — записать?»
	// Root: папка данных для scrin (пути — от неё; писать — только в thema/); пусто — файлы недоступны
	Root string
	Limit   int // лимит шагов
	Ask     func(q string) bool
	Unknown []string // база нераспознанных предикаций (канонический текст)
	steps   int
	allowed int
	// caveo: глубина fixer — нераспознанное внутри не вопрос, а ошибка (caught)
	caveo int
	pends []pend          // вопросы, отложенные до границы записи (askAt)
	nest  int             // уровень машины: loop внутри Go-кода (Raw, ядро) — глубже 1
	at    *format.Value   // на время вопроса (askAt) — значение последней выполненной записи: снимок доступен (Snap)
	atI   int             // номер задаваемого вопроса в pends
	resume format.Value
	vacant  bool // блок кончился ложным переходом последней модели («иначе» нет) — kBlock
	stop bool // последний вызов фрейма отказался от операндов — exit, читает zept
}  // значение последней выполненной записи восстановленной машины (Restit → Contin)
```
[[Binding]] [[BlockKey]] [[BlockNode]] [[Frame]] [[KernRef]] [[Kont]] [[Pend]] [[Value]]