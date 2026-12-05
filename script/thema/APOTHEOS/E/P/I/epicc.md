```
// epicC: epic Тема — собрать код из темы и сверить с файлами script; ответ — расхождения строками, пусто — тема совпадает с кодом;
// ссылки [[ ]] под кодом концептов Go — из вызовов (epicLinks): тема текущая — записываются (в ответе — что изменилось), иначе — только расхождения
func (q *Medium) epicC(arg format.Value) (format.Value, bool) {
if arg.Kind != format.Term {q.in.RawErr = fmt.Errorf("epic Тема — имя темы"); return format.Value{}, false}
dir := filepath.Join(q.themaRoot(), arg.Text)
if !exists(dir) {q.in.RawErr = fmt.Errorf("темы %s нет", arg.Text); return format.Value{}, false}
idx := themeIndex(dir)
r := epicCheck(idx, q.dir)
cur, out := format.SameTerm(arg.Text, q.theme), r.out
if cur && r.whole {q.epicErr = nil}
if cur && r.whole && len(r.changed) > 0 {
	b, ok := q.epicBuild(r)
	if ok {
		out = b
		if os.Getenv("EPI_NEXT") == "" {out = append(out, "перезапустите сервер")} else if bin, err := q.epicBin(); err != nil {out = append(out, "сервер не собрался: "+err.Error())} else {q.restart = bin; out = append(out, "перезапуск")}
	} else {out = append(out, b...)}}
out = append(out, q.epicLinked(idx, r.segs, epicAllLinks(r.files, r.segs), cur)...)
sort.Strings(out); return strList(out), true }
```
[[EpicAllLinks]] [[EpicBin]] [[EpicBuild]] [[EpicCheck]] [[EpicLinked]] [[Exists]] [[Kind]] [[Medium]] [[SameTerm]] [[Strlist]] [[ThemaRoot]] [[ThemeIndex]] [[Value]]
