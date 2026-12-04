```
// epicC: epic Тема — собрать код из темы и сверить с файлами script; ответ — расхождения строками, пусто — тема совпадает с кодом;
// ссылки [[ ]] под кодом концептов Go — из вызовов (epicLinks): тема текущая — записываются (в ответе — что изменилось), иначе — только расхождения
func (q *Medium) epicC(arg format.Value) (format.Value, bool) {
if arg.Kind != format.Term {q.in.RawErr = fmt.Errorf("epic Тема — имя темы"); return format.Value{}, false}
dir := filepath.Join(q.themaRoot(), arg.Text)
if !exists(dir) {q.in.RawErr = fmt.Errorf("темы %s нет", arg.Text); return format.Value{}, false}
idx := themeIndex(dir)
out, files, segs := epicCheck(idx, q.dir)
out = append(out, q.epicLinked(idx, segs, epicLinks(files, segs), format.SameTerm(arg.Text, q.theme))...)
sort.Strings(out); return strList(out), true }
```
[[EpicCheck]] [[EpicLinked]] [[EpicLinks]] [[Exists]] [[Kind]] [[Medium]] [[SameTerm]] [[Strlist]] [[ThemaRoot]] [[ThemeIndex]] [[Value]]
