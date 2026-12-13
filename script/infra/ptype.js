// script/infra/ptype.js — элементы страницы, константы и состояние панели
// log: лента
const log = document.getElementById("log");
// inp: строка ввода
const inp = document.getElementById("i");
// sel: сеансы
const sel = document.getElementById("seans");
// note: подсказка в шапке
const note = document.getElementById("note");
// tsel: темы
const tsel = document.getElementById("thema");
// dies: сегодня — день года и день от нулевого дня (Gdata)
const dies = document.getElementById("dies");
// cardBox: место карточки справа
const cardBox = document.getElementById("card");
// граф nexus: размеры узлов и промежутков
const NXG = { padding: 24, nodeW: 80, nodeH: 40, vSpacing: 10, hSpacing: 32, groupGap: 24, collectorGap: 24 };
const SVGNS = "http://www.w3.org/2000/svg";
// связи с прямым и обратным списком (линза ⊞)
const linkKeys = ["Taxon", "Links", "Attrib", "Preposit", "Radix", "Defs", "I-process"];
// hist: история ввода ленты
let hist = [];
// hpos: место в истории ввода (стрелки в строке ввода)
let hpos = 0;
// writable: сеанс открыт для записи
let writable = false;
// last: последнее состояние сервера
let last = null;
// режим строки ввода: new, rename, clone, cnew, concept
let mode = null;
// ответ на вопрос trans — имя концепта
let conceptDone = null;
// asking: вопрос диспетчера ждёт ответа — блок вопроса в ленте; пока он есть, предикации не отправляются
let asking = null;
// линзы карточки: включена или нет
const lens = { graph: true, taxon: false, rank: false, tabs: false, process: false, content: true, corpus: false, slots: false };
// cardName: имя концепта в карточке
let cardName = null;
// cardSys: карточка — системный фрейм sdict
let cardSys = false;
// cardTimer: таймер карточки
let cardTimer = null;
// cloneSrc: источник клона
let cloneSrc = "";
// cardGen: поколение сборки карточки
let cardGen = 0;
// cardFind: найденное внутри концепта { name, ext, q }
let cardFind = null;
// pstack: история панели (←)
let pstack = [];
// qwestKey: ключ открытого списка qwest
let qwestKey = null;
// фон дня недели: класс body по номеру дня (0 — воскресенье)
const days = ["day-sunday", "day-monday", "day-tuesday", "day-wednesday", "day-thursday", "day-friday", "day-saturday"];
// pvals: допустимые значения параметров (системный фрейм Spectr) — подбор значения в ⊞
let pvals = null;
