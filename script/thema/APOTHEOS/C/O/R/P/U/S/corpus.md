```
// corpus: тело концепта в песочнице — контекст темы заново, без записи, вопросов и протокола; строки тела по порядку; sys — системный фрейм: контекст только из sdict
// с интерпретацией (у определения «Ф.П : …» — значение Ф.П после него) и итог — интерпретация фрейма по имени;
// in — роли входа (In) со значениями по умолчанию; args — значения ролей из линзы (вместо умолчаний, только в песочнице);
// у роли нет значения — строки тела не вычисляются, итог — ошибка вызова с подсказкой; путь выполнения: условие ложно — «ложь — дальше»,
// истинно — значение строки, строки после неё — «не выполняется»
func (q *Medium) corpus(name string, args map[string]string, sys bool) map[string]any {
p := q.pathOf(name, sys)
if p == "" {return map[string]any{"error": "концепта " + name + " нет"}}
b, err := arca.Read(p)
if err != nil {return map[string]any{"error": err.Error()}}
lines, err := disp.ConceptLines(b)
if err != nil {return map[string]any{"error": err.Error()}}
body, err := bodyLines(p, disp.ConceptName(p, ""))
if err != nil {return map[string]any{"error": err.Error()}}
out := map[string]any{"name": disp.ConceptName(p, "")}
if len(body) == 0 {return out}
env, un, oa := q.env, q.in.Unknown, q.in.OnPrepDef
defer func() {q.env, q.in.Unknown, q.in.OnPrepDef = env, un, oa}()
on, of, ak := q.in.OnParam, q.in.OnFrame, q.in.Ask
fresh := func() error {q.in.OnPrepDef = nil; q.env = disp.NewEnv(nil)
	var err error
	if sys {err = q.loadConceptsIn(q.in, q.env, filepath.Join(q.dir, "sdict"))} else if err = q.loadPrepDefs(); err == nil {err = q.loadConcepts()}
	q.in.OnParam, q.in.OnFrame, q.in.Ask = nil, nil, nil
	for k, v := range args {if err == nil && strings.TrimSpace(v) != "" && k != "" && !strings.ContainsAny(k, " .:[]{}()") {_, err = q.in.Run(out["name"].(string)+"."+k+" : "+v, q.env)}}; return err}
defer func() {q.in.OnParam, q.in.OnFrame, q.in.Ask = on, of, ak}()
if sys {orig := q.in; q.in = disp.New(limit, func(string) bool { return false }); defer func() {q.in = orig}()}
show := func(v format.Value, err error) (string, bool) {if err != nil {return err.Error(), true}; return format.Canon([]format.Value{v}), false}
if err := fresh(); err != nil {out["error"] = err.Error(); return out}
var ins []map[string]any
for _, l := range lines {if disp.IsParam(l) && format.SameTerm(disp.LineKey(l), "In") {if vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:])); err == nil {for _, r := range format.Names(vs) {s, bad := show(q.in.Run(out["name"].(string)+"."+r, q.env)); ins = append(ins, map[string]any{"text": r, "value": s, "error": bad})}}}}
out["in"] = ins
miss := false
for _, r := range ins {if r["value"] == "@none" {r["value"], r["error"], miss = "нет значения — введите", true, true}}
var rows []map[string]any
done := false
for _, l := range body {
	if miss || done {v := ""; if done {v = "не выполняется"}; rows = append(rows, map[string]any{"text": l, "value": v, "error": false, "skip": done}); continue}
	if left, ok := implLeft(l); ok {
		f, err := q.in.Run(left, q.env)
		if err == nil && f.Kind == format.Literal && f.Text == "@false" {rows = append(rows, map[string]any{"text": l, "value": "ложь — дальше", "error": false, "skip": true}); continue}
		if err != nil || f.Kind != format.Literal || f.Text != "@true" {s, _ := show(f, err); if err == nil {s = "условие дало не флаг: " + s}; rows = append(rows, map[string]any{"text": l, "value": s, "error": true}); continue}
		done = true}
	v, err := q.in.Run(l, q.env)
	if k, _, ok := strings.Cut(l, " : "); ok && err == nil && strings.Contains(k, ".") && !strings.ContainsAny(k, " ([{") {v, err = q.in.Run(k, q.env)}
	s, bad := show(v, err)
	rows = append(rows, map[string]any{"text": l, "value": s, "error": bad})}
out["lines"] = rows
if err := fresh(); err != nil {out["error"] = err.Error(); return out}
s, bad := show(q.in.Run(out["name"].(string), q.env))
out["result"], out["rerror"] = s, bad; return out }
```
[[BodyLines]] [[Canon]] [[ConceptLines]] [[ConceptName]] [[ImplLeft]] [[IsParam]] [[Kind]] [[Limit]] [[LineKey]] [[LoadPrepDefs]] [[LoadConcepts]] [[LoadConceptsIn]] [[Medium]] [[Names]] [[New]] [[NewEnv]] [[Parse]] [[Pathof]] [[Read]] [[Run]] [[SameTerm]] [[Value]]
