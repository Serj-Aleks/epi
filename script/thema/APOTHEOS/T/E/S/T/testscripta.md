```
// TestScripta: заскриптованные функции — файлы *.epi папки proba, каждый в своём контексте и со своей пустой папкой данных (scrin); строка «[ предикация ] -> ответ»,
// ответ — канонический текст интерпретации, «mistk "текст"» — ошибка, в сообщении которой есть этот текст,
// «notintrprt "текст"» — не распознано: вопрос «записать?», в котором есть этот текст
func TestScripta(t *testing.T) {
files, _ := filepath.Glob("*.epi")
if len(files) == 0 {t.Fatal("нет файлов *.epi")}
for _, f := range files {
	b, err := os.ReadFile(f)
	if err != nil {t.Fatal(err)}
	in, env := disp.New(10000, nil), disp.NewEnv(nil)
	sdictLoad(t, in, env)
	in.Root = t.TempDir()
	var asked []string
	in.Ask = func(q string) bool {asked = append(asked, q); return false}
	for n, vs := range disp.EpiLines(b) {
		if len(vs) < 3 || vs[0].Kind != format.Array || vs[1].Kind != format.Op || vs[1].Text != "->" {t.Errorf("%s: модель %d не формы «[ предикация ] -> ответ»", f, n+1); continue}
		pred, want := format.Canon(vs[0].Items), vs[2:]
		mark := func(m string) (string, bool) {return want[len(want)-1].Text, len(want) == 2 && want[0].Text == m && want[1].Kind == format.String}
		asked = nil
		v, err := in.Run(pred, env)
		if w, ok := mark("notintrprt"); ok {
			if len(asked) == 0 || !strings.Contains(strings.Join(asked, " "), w) {t.Errorf("%s:%d: %s = %v %v, ждём вопрос «%s», вопросы: %v", f, n+1, pred, v, err, w, asked)}; continue}
		if w, ok := mark("mistk"); ok {
			if err == nil || !strings.Contains(err.Error(), w) {t.Errorf("%s:%d: %s = %v %v, ждём ошибку «%s»", f, n+1, pred, v, err, w)}; continue}
		if err != nil || v.String() != format.Canon(want) {t.Errorf("%s:%d: %s = %v %v, ждём %s", f, n+1, pred, v, err, format.Canon(want))}}}}
```
[[Canon]] [[EpiLines]] [[Kind]] [[New]] [[NewEnv]] [[Run]] [[SdictLoad]] [[Value-string]]