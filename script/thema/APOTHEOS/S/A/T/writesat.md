```
// writeSat: записать спутник; прямой список Links — ссылки [[ ]] спутников md и html вместе (в ссылке не имя концепта — ошибка, Links не меняются), обратные — в памяти (writeLink); json проверяется на читаемость и перечитывает контекст темы (тело Corpus)
func (q *Medium) writeSat(name, ext, text string) error {
p := q.satFile(name, ext, false)
if p == "" {return os.ErrNotExist}
if q.inSdict(p) {return fmt.Errorf("%s — системный фрейм (sdict): спутники меняются через репозиторий", name)}
if ext == "json" && !json.Valid([]byte(text)) {return fmt.Errorf("json не читается — нужны фигурные скобки { … } вокруг пар «ключ : значение»")}
if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {return err}
if err := os.WriteFile(p, []byte(text), 0644); err != nil {return err}
if ext == "json" {q.env = disp.NewEnv(nil); if err := q.loadAliases(); err != nil {return err}; if err := q.loadConcepts(); err != nil {return err}}
if k := strings.ToLower(name); q.cidx[k] != "" {if ns := q.transcl(q.cidx[k]); len(ns) > 0 {q.tidx[k] = ns} else {delete(q.tidx, k)}}
if (ext != "md" && ext != "html") || !strings.HasPrefix(q.conceptPath(name), q.themaDir()) {return nil}
text = ""
for _, t := range []string{"md", "html"} {if b, err := os.ReadFile(q.satFile(name, t, false)); err == nil {text += string(b) + "\n"}}
v, err := q.core.Invoke("Nomin", []format.Value{{Kind: format.String, Text: text}}, q.cenv)
if err != nil {return fmt.Errorf("%v; md записан, Links не изменены", err)}
var pred []format.Value
for _, n := range v.Items {pred = append(pred, format.Value{Kind: format.Term, Text: n.Text})}; return q.writeLink(conceptName(q.conceptFile(name), ""), "Links", pred, q.themaDir(), true) }
```
[[ConceptFile]] [[ConceptName]] [[ConceptPath]] [[InSdict]] [[Invoke]] [[Kind]] [[LoadAliases]] [[LoadConcepts]] [[Medium]] [[NewEnv]] [[SatFile]] [[ThemaDir]] [[Transcl]] [[Value]] [[WriteLink]]