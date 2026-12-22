```
// writeSat: записать спутник (тот же текст — ничего не пишется и не пересчитывается, ответ — false); прямой список Links — ссылки [[ ]] спутников md и html вместе (в ссылке не имя концепта — ошибка, Links не меняются), обратные — в памяти (writeLink); json проверяется на читаемость и перечитывает контекст темы (тело Corpus)
func (q *Medium) writeSat(name, ext, text string) (bool, error) {
p := q.satFile(name, ext, false)
if p == "" {return false, os.ErrNotExist}
if q.inSdict(p) {return false, fmt.Errorf("%s — системный фрейм (sdict): спутники меняются через репозиторий", name)}
if b, err := arca.Read(p); err == nil && string(b) == text {return false, nil}
if ext == "json" && !json.Valid([]byte(text)) {return false, fmt.Errorf("json не читается — нужны фигурные скобки { … } вокруг пар «ключ : значение»")}
if err := arca.MkDir(filepath.Dir(p)); err != nil {return false, err}
if err := arca.Write(p, []byte(text)); err != nil {return false, err}
if ext == "json" {q.env = disp.NewEnv(nil); if err := q.loadPrepDefs(); err != nil {return false, err}; if err := q.loadConcepts(); err != nil {return false, err}}
if k := strings.ToLower(name); q.cidx[k] != "" {if ns := q.transcl(q.cidx[k]); len(ns) > 0 {q.tidx[k] = ns} else {delete(q.tidx, k)}}
if (ext != "md" && ext != "html") || !strings.HasPrefix(q.conceptPath(name), q.themaDir()) {return true, nil}
text = ""
for _, t := range []string{"md", "html"} {if b, err := arca.Read(q.satFile(name, t, false)); err == nil {text += string(b) + "\n"}}
v, err := q.core.Invoke("Nomin", []format.Value{{Kind: format.String, Text: text}}, q.cenv)
if err != nil {return true, fmt.Errorf("%v; md записан, Links не изменены", err)}
var pred []format.Value
for _, n := range v.Items {pred = append(pred, format.Value{Kind: format.Term, Text: n.Text})}; return true, q.writeLink(disp.ConceptName(q.conceptFile(name), ""), "Links", pred, q.themaDir(), true) }
```
[[ConceptFile]] [[ConceptName]] [[ConceptPath]] [[InSdict]] [[Invoke]] [[Kind]] [[LoadPrepDefs]] [[LoadConcepts]] [[Medium]] [[MkDir]] [[NewEnv]] [[Read]] [[SatFile]] [[ThemaDir]] [[Transcl]] [[Value]] [[Write]] [[Writelink]]
