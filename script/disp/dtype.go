// epi/script/disp/dtype.go
package disp
import ("strings"; "sync"; "sync/atomic"; "time"; "epi/script/format")
// Prep: интерпретатор препозиции; ok=false — для таких аргументов интерпретации нет (в базу нераспознанных)
type Prep func(a, b *format.Value) (format.Value, bool)
// Interp: среда интерпретации
type Interp struct {
	prepIdx map[string]kernRef // препозиция → интерпретатор и фрейм (prepOf)
	prepN   int                // число фреймов при построении prepIdx
	nodi   map[blockKey]*blockNode // блоки, разобранные в узлы (nodus.go)
	stack  []*binding // ячейки фреймов, сохранённые на время вызова (call)
	ks     []kont         // стек выполнения (machn.go)
	vals   []format.Value // операнды препозиции на время её интерпретатора (prepNode): указатели без выделения памяти
	Frames []*Frame // фреймы-интерпретаторы препозиций
	Used   []string // фреймы, интерпретировавшие последнюю Run
	// OnParam: «Фрейм.Параметр : …» записано (фреймы автора сохраняются в теме); ошибка — ответ предикации
	OnParam func(frame, param string, pred []format.Value) error
	// OnAlias: «имя : препозиция» записано (алиасы — системный лексикон)
	OnAlias func(name, target string)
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
	resume format.Value}  // значение последней выполненной записи восстановленной машины (Restit → Contin)
// pend: отложенный вопрос — Q текст; «записать?» — предикация Text; лимит — Limit, остановка после N шагов; lvl — уровень машины
type pend struct {
	Q, Text string
	Limit   bool
	N       int
	lvl     int}
// caught: нераспознанное внутри fixer — прерывает вычисление до fixer, текст — ошибка в паре
type caught struct{ msg string }
// Stopped: пользователь не разрешил продолжать после исчерпания лимита
type Stopped struct{ Steps int }
// Frame: фрейм-интерпретатор, Kernel — препозиции, которые он интерпретирует (история — в протоколе)
type Frame struct {
	Name   string
	Kernel map[string]Prep}
// Env: контекст — модели «имя -> предикация», имена сравниваются по format.Key; vars — nil, пока имён не больше четырёх
type Env struct {
	vars   map[string]*binding
	parent *Env
	// первые имена — прямо в контексте, без таблицы (контекст вызова фрейма — роли In)
	n      int
	ks     [4]string
	bs     [4]*binding}
// binding: связь имени — модель «имя -> предикация»; у фрейма — параметры в ячейках; one — место для готового значения (pred — срез one, без отдельного выделения памяти);
// depth — глубина вызова фрейма с In или Ex (его параметры живут на время вызова и в файл не пишутся); kept — связь сохранена (ячейки на время вызова, контекст вызова),
// новое значение пишется в новую связь; solid — в one было значение, разбираемое в узлы, на месте не переписывается (store)
type binding struct {
	pred   []format.Value // правая часть модели «имя -> …»
	env    *Env           // контекст, в котором она записана
	params *pset          // параметры фрейма: «Фрейм.Параметр : …»; параметров вне фрейма нет
	one    [1]format.Value
	depth  int
	kept   bool
	solid  bool}
// pset: параметры фрейма в нумерованных ячейках; номер имени (idx) даётся при первой записи и не меняется; роли In (roles, их ключи rkeys) прочитаны по связи In (inB); bad — в In не имя роли
type pset struct {
	idx   map[string]int
	cells []*binding
	inB   *binding
	roles []string
	rkeys []string
	bad   bool}
// look: запомненный поиск имени — найденная связь, пока версия определений та же и поиск начат с того же контекста
type look struct {
	ver  uint64
	from *Env
	b    *binding}
var (
	none  = format.Value{Kind: format.Literal, Text: "@none"}
	vtrue = format.Value{Kind: format.Literal, Text: "@true"}
	vfals = format.Value{Kind: format.Literal, Text: "@false"}
	// Nun: часы интерпретатора (nun, chron.go); в тестах подменяются
	Nun = time.Now
	// defVer: версия определений — растёт при каждой записи имени в контекст (Env.set); запомненный узлом поиск с другой версией — заново
	defVer atomic.Uint64
	// patterns: шаблоны exmpl, уже разобранные: строка → *regexp.Regexp
	patterns sync.Map)
type slot struct {
	def    *format.Value  // ключ определения «Ключ : …»
	alias  bool           // «имя : препозиция» — алиас препозиции
	prefix *format.Value  // препозиция в начале
	a      []format.Value // операнд: значение или «Терм { аргументы }»
	op     *format.Value
	b      []format.Value
	val    []format.Value // значение определения — токены после «Ключ :», собираются один раз (defOf)
	ok     bool}
type pred struct {
	left, right *slot
	toks        []format.Value
	ok          bool}
type reader struct{ vs []format.Value; raw map[string]func(format.Value) (format.Value, bool) } // raw — препозиции с невычисляемым операндом (Interp.Raw)
// aliasParam: параметр-синоним — X.Alias : Y или X.Alias : [ Y Z ], тогда Y — тот же фрейм, что X
const aliasParam = "Alias"
// blockKey: блок по началу и длине — ключ блоков, разобранных в узлы (Interp.nodi)
type blockKey struct{ first *format.Value; n int }
// kernRef: интерпретатор препозиции и его фрейм (Interp.prepIdx)
type kernRef struct{ p Prep; f *Frame }
// nodus: узел — часть предикации, разобранная один раз и готовая к выполнению (nodEval, nodus.go): litNode, exprNode, failNode, getNode, applyNode, paramNode, defNode, prepNode
type nodus = any
// blockNode: блок — одно значение (one) или предикации по порядку; vs — исходные значения (снимок пишет блок текстом)
type blockNode struct {
	vs    []format.Value
	one   nodus
	preds []predNode}
// predNode: предикация — левый и правый слоты модели; cand — препозиции-термы, у которых может не быть интерпретатора (тогда — Forma);
// kn — число фреймов, при котором у всех cand интерпретатор есть (formaNode)
type predNode struct {
	seg, toks   []format.Value
	cand        []string
	kn          int
	ok          bool
	left, right nodus}
// litNode: готовое значение
type litNode struct{ v format.Value }
// exprNode: ( … ) — блок вычисляется сейчас; arr — [ … ] правым слотом модели, в своём контексте
type exprNode struct {
	b   *blockNode
	arr bool}
// failNode: запись, которую ядро не распознаёт, — вопрос «записать?» с причиной why
type failNode struct {
	a   []format.Value
	why string}
// getNode: :терм — значение имени без вычисления
type getNode struct{ a []format.Value }
// applyNode: аппликация объекта по имени — вызов фрейма с аргументами или без
type applyNode struct {
	a   []format.Value
	key string
	l   look}
// paramNode: «Фрейм.Параметр» — значение параметра; номер ячейки i запомнен для набора параметров ps; узлы живой формулы (lb) — по началу (lp) и длине (ln) её предикации
type paramNode struct {
	a      []format.Value
	frame, param string
	fk, pk string
	l      look
	ps     *pset
	i      int
	lp     *format.Value
	ln     int
	lb     *blockNode}
// defNode: определение; field — «Фрейм.Параметр : значение», now: ( … ) вычисляется сейчас, иначе связывается без вычисления; номер ячейки i запомнен для ps
type defNode struct {
	s            *slot
	field        bool
	frame, param string
	fk, pk       string
	now          *blockNode
	l            look
	ps           *pset
	i            int}
// prepNode: препозиция в начале или между операндами; запомнено: символ (sym; fixed — символ-оператор, искать не нужно), интерпретатор (kf) и его фрейм (kfr)
// для символа ksym при числе фреймов kn; spec — препозиция, разбирающая слот сама (rescr, reduc …); raw — операнд без вычисления (Raw); rec — узел recur
type prepNode struct {
	s     *slot
	a, b  nodus
	rec   nodus
	l     look
	key   string
	sym   string
	fixed bool
	kn    int
	ksym  string
	kf    Prep
	kfr   *Frame
	spec  func(*Interp, *prepNode, *Env, *format.Value) (bool, error)
	raw   bool}
// kont: запись стека выполнения (machn.go) — узел, его контекст и место (ph), где продолжить; значение ребёнка приходит в acc записи-родителя;
// res, va, i, cnt — состояние записи; вызов фрейма: name, fr, ячейки на время вызова (local, mark, cnt) или прежние связи (keep, olds), контекст тела inst, связи аргументов bs, аргументы es;
// aux — состояние order и vecsl
type kont struct {
	op, ph uint8
	local  bool
	i, cnt int
	mark   int
	env    *Env
	inst   *Env
	bn     *blockNode
	pn     *prepNode
	dn     *defNode
	rn     *recurNode
	fr     *binding
	name   string
	keep   []string
	olds   []*binding
	bs     []binding
	es     []format.Entry
	aux    any
	res    format.Value
	va     format.Value}
// opBlock…opFixer: виды записей стека (kont.op, machn.go)
const (opBlock = iota; opPrep; opVia; opDef; opCall; opRecur; opReduc; opOrder; opVecsl; opMistk; opFixer)
// sortSt: состояние order — слияние снизу вверх: a — текущий порядок, b — следующий; отрезки длины width, сливаются [lo,mid) и [mid,hi): i, j — откуда, o — куда; on — слияние идёт
type sortSt struct {
	name           string
	fb             *binding
	a, b           []format.Value
	width, lo, mid int
	hi, i, j, o    int
	on             bool}
// vecslSt: состояние vecsl с фреймом — строка, вхождения (ix), сколько групп подаётся (n), собранное (out) до last, очередное вхождение j
type vecslSt struct {
	str, name string
	fb        *binding
	ix        [][]int
	n, last   int
	j         int
	out       strings.Builder}
// recurNode: recur { In : … As : Фрейм.Параметр Corpus : [ … ] }; zf — фрейм zycle (для Used) при числе фреймов zn
type recurNode struct {
	s    *slot
	src  nodus
	as   defNode
	body *blockNode
	zn   int
	zf   *Frame}
// snapshot: снимок; Envs, Binds, Psets — по номерам; ссылка на контекст: номер, -1 — нет, -2-r — корневой r (r-й предок корня)
type snapshot struct {
	Steps, Allowed, Caveo int
	Used, Unknown        []string
	Pends                []pend
	Acc                  string
	Stack                []int
	Envs                 []snapEnv
	Binds                []snapBind
	Psets                []snapPset
	Ks                   []snapKont}
type snapEnv struct {
	Parent int
	Keys   []string
	Binds  []int}
// snapBind: связь; Root ≥ 0 — связь корневого контекста Root по имени Key (после перезапуска — та, что загружена, или новая)
type snapBind struct {
	Pred         string
	One          bool
	Env, Params  int
	Depth        int
	Kept, Solid  bool
	Root         int
	Key          string}
type snapPset struct {
	Idx   map[string]int
	Cells []int}
// snapKont: запись стека; узел записи не пишется — он в слоте предикации записи-блока под ней (Block — текст блока)
type snapKont struct {
	Op, Ph          uint8
	I, Cnt, Mark    int
	Local           bool
	Env, Inst, Fr   int
	Block, Name     string
	Keep            []string
	Olds            []int
	NBs             int
	Res, Va         string
	Sort            *snapSort
	Vecsl           *snapVecsl}
type snapSort struct {
	Name                   string
	Fb                     int
	A, B                   string
	Width, Lo, Mid, Hi     int
	I, J, O                int
	On                     bool}
type snapVecsl struct {
	Str, Name, Out string
	Fb             int
	Ix             [][]int
	N, Last, J     int}
// snapper: обход графа — номера контекстов, связей и наборов параметров
type snapper struct {
	roots  []*Env
	rootOf map[*binding]struct{ r int; k string }
	envs   map[*Env]int
	binds  map[*binding]int
	psets  map[*pset]int
	s      *snapshot}
// Model: модель фрейма в файле концепта — гаусс-индекс G (пустой — индекс дадут при записи), левый L и правый R слот текстом; разобранные слоты — по первому обращению (dmodl.go)
type Model struct {
	G, L, R string
	lv, rv  []format.Value} // слоты разобранными (slots); текст L, R — для записи
// CorpusKey: модель тела фрейма — индексы моделей тела по порядку выполнения (dmodl.go)
const CorpusKey = "Corpus"
