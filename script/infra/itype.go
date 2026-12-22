// epi/script/infra/itype.go
package main
import ("embed"; "regexp"; "sync"; "epi/script/disp"; "epi/script/format")
// страница панели: разметка, стили, код
//go:embed index.html style.css favicon.svg *.js
var page embed.FS
// Turn — шаг диалога: предикация, интерпретация, фреймы-интерпретаторы
type Turn struct {
	Pred   string   `json:"pred"`
	Answer string   `json:"answer"`
	Frames []string `json:"frames"`
	Error  bool     `json:"error,omitempty"`}
// Reply — ответ сервера: шаг завершён (Turn) или диспетчер спрашивает
type Reply struct {
	Turns    []Turn `json:"turns,omitempty"`
	Question string   `json:"question,omitempty"`
	Options  []string `json:"options,omitempty"`} // варианты ответа на вопрос с выбором
// SeansRow — сеанс в списке сеансов: имя, закрыт ли
type SeansRow struct {
	Name   string `json:"name"`
	Closed bool   `json:"closed"`}
// ask — вопрос диспетчера или транслятора; Options пусто — вопрос «да / нет»
type ask struct {
	Text    string
	Options []string}
// job: интерпретация в отдельной горутине — вопросы в браузер, ответы, итог; rest — предикация в работе и оставшиеся в строке
type job struct {
	questions chan ask
	answers   chan string // «y», «n» или выбранный вариант
	done      chan []Turn
	rest      []string // предикация, на которой задание, и оставшиеся в строке
	turns     []Turn
	known     int}     // сколько нераспознанного было до задания
// Medium — среда интерпретатора, состояние: фреймы-интерпретаторы общие, контекст — у сеанса
type Medium struct {
	mu      sync.Mutex
	lords   map[string][]int // ключи литерального порядка имён (litKey)
	in      *disp.Interp
	dir     string
	theme   string // активная тема (папка thema/<имя>) или ""
	cur     string // текущий сеанс (имя файла) или ""
	closed  bool
	gidMax int // наибольший выданный Gid — номером; -1 — ещё не выдавались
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
const limit = 10000
// coreLimit: лимит шагов интерпретатора ядра — системные фреймы обходят весь текст (сеанс ~ 100 000 строк); защита от бесконечного цикла остаётся
const coreLimit = 1000000
// sysTheme: системная тема — её концепты (активные фреймы) видны во всех темах, концепт текущей темы важнее
const sysTheme = "ACTUS"
// qwestTypes: спутники, в которых ищет qwest
var qwestTypes = []string{"md", "html", "json", "xml", "txt"}
// reTags: теги html — разметка, которую убирает qtext
var reTags = regexp.MustCompile(`<[^>]*>`)
// reMarks: знаки md — разметка, которую убирает qtext
var reMarks = regexp.MustCompile("[#*_`\\[\\]{}|>]+")
// reSpace: пробелы подряд — qtext сводит к одному
var reSpace = regexp.MustCompile(`\s+`)
// satTypes: типы спутников концепта
var satTypes = []string{"md", "json", "svg", "css", "xml", "html", "txt"}
// refKeys: параметры концепта, в значениях которых — имена концептов
var refKeys = []string{"Alias", "Attrib", "Preposit", "Radix", "Taxon", "Links", "Defs", "I-process", "I-sort"}
// reToken: слово имени
var reToken = regexp.MustCompile(`[\p{L}\p{N}_-]+`)
// reRefMark: ссылка [[Имя]] или трансклюзия {{Имя}} с именем
var reRefMark = regexp.MustCompile(`(\[\[|\{\{)([^\]\}]+)(\]\]|\}\})`)
// linkOrder: связи локального контекста — оси (Radix, Attrib, Taxon, Preposit), затем Links, определения (Defs) и процессы (I-process)
var linkOrder = []string{"Radix", "Attrib", "Taxon", "Preposit", "Links", "Defs", "I-process"}
// graphTypes: связи графа, затем Radix, Defs, I-process и вычисляемая Transcl (в списке всегда, на оси — по настройке)
var graphTypes = []string{"Taxon", "Links", "Attrib", "Preposit", "Radix", "Defs", "I-process", "Transcl"}
// graphCodes: коды связей в списке под графом; настройки N-west, West, S-west, Nord, List — именами связей
var graphCodes = map[string]string{"Themes": "TM", "Alias": "AL", "Attrib": "AT", "Preposit": "PP", "Taxon": "TX", "Links": "LK", "Radix": "RX", "Defs": "DF", "I-process": "IP", "Transcl": "TC"}
// gnode: узел графа — имя, картинка, цвет, соседи (в подсказке); Type theme — узел-тема, Theme — тема соседа
type gnode struct {
	Name      string  `json:"name"`
	Icon      string  `json:"icon,omitempty"`
	Color     string  `json:"color,omitempty"`
	Type      string  `json:"type,omitempty"`
	Theme     string  `json:"theme,omitempty"`
	Neighbors []gnode `json:"neighbors,omitempty"`}
// dicts: указатель словаря с формами слов — объекты темы
type dicts struct{ obj map[string]string }
// reImg: картинка в контенте — md ![…](файл) или html <img src="файл">
var reImg = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)\)|<img[^>]*\ssrc="([^"]+)"`)
// gidName: параметр постоянного идентификатора концепта — номер рождения среди всех тем автора гаусс-индексом, строкой: Gid : "OOOOIZ"
const gidName = "Gid"
// gidWidth: длина Gid — 6 знаков, 34 012 224 номера
const gidWidth = 6
// gidMaxName: наибольший выданный Gid в state.epi — гаусс-индексом, строкой: Gidmax : "OOOVZO"
const gidMaxName = "Gidmax"
// nuldName, nuldDefault: нулевой день счёта дней в state.epi (Gdata) — по умолчанию 5 сентября 2018
const nuldName, nuldDefault = "Nuld", "2018-09-05"
// collisHit: имя и место, где оно есть (metrCollis): тема, sdict, radix
type collisHit struct {name, place string}
// collisItem: коллизия (metrCollis) — группа, запись для ответа, места, которые в ней участвуют
type collisItem struct {group string; val format.Value; places []string}
// nexusSim: сходство концепта с другим (metrNexus) — файл другого, доля общих пар в процентах, общих пар, общих по осям
type nexusSim struct {p string; pct, n int; by map[string]int}
// sysParams: параметры, которые понимает система — связи, роль и облик карточки, оси и списки графа, место
var sysParams = []string{"Taxon", "Links", "Attrib", "Preposit", "Radix", "Alias", "Rank", "Tabs", "I-sort", "Process", "I-process", "Content", "Color", "Defs", "Deep", "N-west", "West", "S-west", "Nord", "Graph", "List", "Locus", "Gid"}
// sdictSource: архив ветки panel — источник обновления sdict (кнопка ↻ в списке sdict)
const sdictSource = "https://github.com/Serj-Aleks/epi/archive/refs/heads/panel.tar.gz"
