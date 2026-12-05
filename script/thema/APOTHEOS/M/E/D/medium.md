```
// Medium — среда интерпретатора, состояние: фреймы-интерпретаторы общие, контекст — у сеанса
type Medium struct {
	mu      sync.Mutex
	lords   map[string][]int // ключи литерального порядка имён (litKey)
	in      *disp.Interp
	dir     string
	theme   string // активная тема (папка thema/<имя>) или ""
	cur     string // текущий сеанс (имя файла) или ""
	closed  bool
	restart string // epic записал новый код — собранный сервер (epicBin); после ответа его путь — сторожу, этот выходит (restartWith, supervise)
	epicErr map[string][]string // ошибки последней сборки epic по концептам (ключ — имя строчными) — карточка концепта показывает их сверху
	env     *disp.Env
	turns   []Turn
	pending *job
	pPred   string // предикация, по которой ждёт ответа вопрос
	pQuest  string
	pOpts   []string
	pRest   string // прерываемое: предикация, на которой вопрос, и оставшиеся в строке — в state.epi (Pendens), чтобы перезапуск сервера их не потерял
	choose  func(text string, opts []string) string // вопрос с выбором в текущей интерпретации
	cidx    map[string]string // концепты темы: имя (строчными) → файл
	core    *disp.Interp // интерпретатор ядра: только системные фреймы sdict (тема на ядро не влияет)
	cenv    *disp.Env
	reload  []string // фреймы, слоты которых записаны (writeSlot): перечитываются в контекст после предикации (reloadFrames)
	tidx    map[string][]string // трансклюзии темы: имя (строчными) → включаемые концепты
	inv     map[string]map[string][]string // обратные связи темы: связь → цель (строчными) → кто ссылается (invIndex)
	rinv    map[string][]string} // обратный Radix корней лексикона по всем темам: корень (строчными) → концепты; nil — построить (radixIndex)
```
[[Env]] [[Interp]] [[Job]] [[Turn]]
