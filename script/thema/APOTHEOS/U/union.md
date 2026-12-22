```
// union: union [ Главный A B … ] — объединение без удаления (принцип 30.11: знание не удаляется): главного нет — заводится (как «Главный : []»),
// без Rank — становится таксоном (Rank : 0); у A, B … в Taxon добавляется главный (обратный список ведётся сам); в md главного дописываются
// трансклюзии {{A}} {{B}} … и строка ссылок [[A]] [[B]] … (то, что уже есть, — нет; Links — из ссылок); содержание A, B … не меняется; ответ — имя главного
func (q *Medium) union(arg format.Value) (format.Value, bool) {
if q.theme == "" || arg.Kind != format.Array || len(arg.Items) < 2 {return format.Value{}, false}
var ns []string
for i, v := range arg.Items {
	if v.Kind != format.Term {return format.Value{}, false}
	if format.Has(ns, v.Text) {q.in.RawErr = fmt.Errorf("%s — дважды", v.Text); return format.Value{}, false}
	if i > 0 && q.cidx[strings.ToLower(v.Text)] == "" {q.in.RawErr = fmt.Errorf("концепта %s в теме нет", v.Text); return format.Value{}, false}
	ns = append(ns, v.Text)}
fail := func(err error) (format.Value, bool) {q.in.RawErr = err; return format.Value{}, false}
main := ns[0]
if p := q.cidx[strings.ToLower(main)]; p != "" {main = disp.ConceptName(p, "")} else if err := q.writeBody(main, nil); err != nil {return fail(err)}
if setting(q.conceptFile(main), "Rank") == "" {if err := q.writeConcept(main, "Rank", []format.Value{{Kind: format.Integer, Text: "0"}}); err != nil {return fail(err)}}
md, _ := arca.Read(q.satFile(main, "md", false))
text, refs := strings.TrimRight(string(md), "\n"), ""
for _, n := range ns[1:] {
	n = disp.ConceptName(q.cidx[strings.ToLower(n)], "")
	ts := disp.ReadLink(q.conceptFile(n), "Taxon")
	if !format.Has(ts, main) {if err := q.writeConcept(n, "Taxon", []format.Value{listBlock(append(ts, main))}); err != nil {return fail(err)}}
	if !strings.Contains(text, "{{"+n+"}}") {text += "\n{{" + n + "}}"}
	if !strings.Contains(text, "[["+n+"]]") {refs += " [[" + n + "]]"}}
if refs != "" {text += "\n\n" + strings.TrimSpace(refs)}
if _, err := q.writeSat(main, "md", strings.TrimLeft(text, "\n")+"\n"); err != nil {return fail(err)}
q.indexConcepts()
q.env = disp.NewEnv(nil)
if q.loadPrepDefs() != nil || q.loadConcepts() != nil {return format.Value{}, false}; return format.Value{Kind: format.Term, Text: main}, true }
```
[[ConceptFile]] [[ConceptName]] [[Has]] [[IndexConcepts]] [[Kind]] [[ListBlock]] [[LoadPrepDefs]] [[LoadConcepts]] [[Medium]] [[NewEnv]] [[Read]] [[ReadLink]] [[SatFile]] [[Setting]] [[Value]] [[WriteBody]] [[WriteConcept]] [[WriteSat]]
