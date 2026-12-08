```
// epicz: epic Тема — собрать код из темы и сверить с файлами script (epic.EpicCheck); ответ — расхождения строками, пусто — тема совпадает с кодом;
// тема текущая и у каждого файла кода есть концепт, а код разошёлся — сборка и проверка в копии (epic.EpicBuild): прошло — файлы script записаны, ответ — «перезапустите сервер»;
// ссылки [[ ]] под кодом концептов Go и js — из кода (epic.EpicLinked): тема текущая — записываются (writeSat; в ответе — что изменилось), иначе — только расхождения
func (q *Medium) epicz(arg format.Value) (format.Value, bool) {
if arg.Kind != format.Term {q.in.RawErr = fmt.Errorf("epic Тема — имя темы"); return format.Value{}, false}
dir := filepath.Join(q.themaRoot(), arg.Text)
if !arca.Exists(dir) {q.in.RawErr = fmt.Errorf("темы %s нет", arg.Text); return format.Value{}, false}
idx := arca.ThemeIndex(dir)
r := epic.EpicCheck(idx, q.dir)
cur, out := format.SameTerm(arg.Text, q.theme), r.Out
if cur && r.Whole && len(r.Changed) > 0 {
	b, ok := epic.EpicBuild(q.dir, r)
	if ok {out = append(b, "перезапустите сервер")} else {out = append(out, b...)}}
for _, l := range epic.EpicLinked(idx, r.Segs, epic.EpicAllLinks(r.Files, r.Segs)) {
	if !cur {out = append(out, l.Name+": связи "+l.Diff); continue}
	if _, err := q.writeSat(l.Name, "md", l.Text); err != nil {out = append(out, l.Name+": "+err.Error()); continue}
	out = append(out, l.Name+": связи записаны "+l.Diff)}
sort.Strings(out); return strList(out), true }
```
[[EpicAllLinks]] [[EpicBuild]] [[EpicCheck]] [[EpicLinked]] [[Exists]] [[Kind]] [[Medium]] [[SameTerm]] [[Strlist]] [[ThemaRoot]] [[ThemeIndex]] [[Value]] [[WriteSat]]
