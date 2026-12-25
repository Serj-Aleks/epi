```
// sdictCheck: системные фреймы, которые вызывает ядро, отвечают: Sdir (путь концепта), Verb и Concord (темы на графе), Nomin (Links), Lord (литеральный порядок), Seans (список сеансов), Versus (строка сеанса), Obscura (база нераспознанных), Lexis и Frasis (транслятор: слова, предложения), Prcdnt (ситуации процесса), Lemma (термины словарей), Dispos (порядок вкладок), Includ (трансклюзии), Synom (группа синонимов), Prob (допустимое имя), Typog (md в html), Novus (имя сеанса), Spectr (значения параметров совпадают с кодом: типы спутников, связи графа; в Plura — все связи); Scrib, Defin пишут файл — не вызываются
func sdictCheck(core *disp.Interp, cenv *disp.Env) error {
a := format.Value{Kind: format.String, Text: "A"}
l := format.Value{Kind: format.Array, Items: []format.Value{{Kind: format.Array, Items: []format.Value{a}}}}
if _, err := core.Invoke("Sdir", []format.Value{a}, cenv); err != nil {return fmt.Errorf("Sdir (путь концепта из букв имени): %v", err)}
if _, err := core.Invoke("Verb", []format.Value{a}, cenv); err != nil {return fmt.Errorf("Verb (термы имени): %v", err)}
if _, err := core.Invoke("Concord", []format.Value{l, l, {Kind: format.Integer, Text: "3"}}, cenv); err != nil {return fmt.Errorf("Concord (совпадение термов имён): %v", err)}
if _, err := core.Invoke("Nomin", []format.Value{{Kind: format.String, Text: "[[A]]"}}, cenv); err != nil {return fmt.Errorf("Nomin (ссылки [[ ]] для Links): %v", err)}
if _, err := core.Invoke("Lord", []format.Value{a}, cenv); err != nil {return fmt.Errorf("Lord (литеральный порядок): %v", err)}
if _, err := core.Invoke("Seans", []format.Value{{Kind: format.String, Text: "-"}}, cenv); err != nil {return fmt.Errorf("Seans (список сеансов): %v", err)}
if _, err := core.Invoke("Versus", []format.Value{a, a, {Kind: format.Literal, Text: "@false"}}, cenv); err != nil {return fmt.Errorf("Versus (строка сеанса): %v", err)}
if _, err := core.Invoke("Obscura", []format.Value{{Kind: format.String, Text: "-"}}, cenv); err != nil {return fmt.Errorf("Obscura (база нераспознанных): %v", err)}
if _, err := core.Invoke("Lexis", []format.Value{a}, cenv); err != nil {return fmt.Errorf("Lexis (термы текста): %v", err)}
if _, err := core.Invoke("Frasis", []format.Value{a}, cenv); err != nil {return fmt.Errorf("Frasis (предложения текста): %v", err)}
if _, err := core.Invoke("Prcdnt", []format.Value{format.Value{Kind: format.Array, Items: []format.Value{}}}, cenv); err != nil {return fmt.Errorf("Prcdnt (ситуации процесса): %v", err)}
if _, err := core.Invoke("Lemma", []format.Value{format.Value{Kind: format.Array, Items: []format.Value{}}}, cenv); err != nil {return fmt.Errorf("Lemma (термины словарей): %v", err)}
if _, err := core.Invoke("Dispos", []format.Value{format.Value{Kind: format.Array, Items: []format.Value{}}, format.Value{Kind: format.Array, Items: []format.Value{}}}, cenv); err != nil {return fmt.Errorf("Dispos (порядок вкладок): %v", err)}
if _, err := core.Invoke("Includ", []format.Value{format.Value{Kind: format.Array, Items: []format.Value{}}}, cenv); err != nil {return fmt.Errorf("Includ (трансклюзии): %v", err)}
if _, err := core.Invoke("Synom", []format.Value{a, format.Value{Kind: format.Array, Items: []format.Value{}}, format.Value{Kind: format.Array, Items: []format.Value{}}, format.Value{Kind: format.Array, Items: []format.Value{}}}, cenv); err != nil {return fmt.Errorf("Synom (группа синонимов): %v", err)}
if _, err := core.Invoke("Prob", []format.Value{a}, cenv); err != nil {return fmt.Errorf("Prob (допустимое имя): %v", err)}
if _, err := core.Invoke("Typog", []format.Value{a, a}, cenv); err != nil {return fmt.Errorf("Typog (md в html): %v", err)}
if _, err := core.Invoke("Novus", []format.Value{{Kind: format.Integer, Text: "0"}}, cenv); err != nil {return fmt.Errorf("Novus (имя сеанса): %v", err)}
axes := append(append([]string{}, graphTypes...), "Themes")
codes := []string{}
for k := range graphCodes {codes = append(codes, k)}
for k, want := range map[string][]string{"Content": satTypes, "N-west": graphTypes, "West": graphTypes, "S-west": graphTypes, "Nord": axes, "List": codes} {
	v, err := core.Run("Spectr."+k, cenv)
	got := []string{}
	if err == nil {for _, x := range v.Items {got = append(got, x.Text)}}
	if !sameSet(got, want) {return fmt.Errorf("Spectr (значения параметров): %s — %v, в коде %v", k, got, want)}}
v, err := core.Run("Spectr.Plura", cenv)
if err != nil {return fmt.Errorf("Spectr.Plura (параметры-списки): %v", err)}
plura := map[string]bool{}
for _, x := range v.Items {plura[strings.ToLower(x.Text)] = true}
for _, t := range append(append([]string{}, graphTypes...), "Alias") {if t != "Transcl" && !plura[strings.ToLower(t)] {return fmt.Errorf("Spectr.Plura (параметры-списки): нет связи %s", t)}}; return nil }
```
[[Env]] [[GraphCodes]] [[GraphTypes]] [[Interp]] [[Invoke]] [[Kind]] [[Run]] [[SameSet]] [[SatTypes]] [[Value]]