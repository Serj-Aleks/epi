```
// trans: ядро интерпретатора trans "текст" → [ предикация ]; атрибут — параметр следующего объекта, иначе предыдущего;
// объект перед объектом без препозиции — атрибут второго («прямыми углами» → Угол.Прямой); числительное — число перед объектом
func (q *Medium) trans(a, b *format.Value) (format.Value, bool) {
if a != nil || b == nil || b.Kind != format.String || q.choose == nil {return format.Value{}, false}
d := dicts{obj: conceptIndex(q.themaDir())}
opts := []string{"preposit", q.theme, "numer", "xdict", "✕"}
var out []format.Value
var attrs []string
lastObj, seg := -1, 0
skip := map[string]bool{}
sents := q.transSentences(b.Text)
ask, si, dot := len(sents) < 2, 0, false
// end: конец предложения — атрибуты без следующего объекта к предыдущему («Угол — прямой» → Угол.Прямой); разделитель « . »
end := func() {
	if len(attrs) > 0 && lastObj >= 0 {out[lastObj].Text += "." + strings.Join(attrs, "."); out[lastObj].Kind = format.Field}
	if n := len(out); n > 0 && out[n-1].Kind == format.Op && out[n-1].Text == ":" {out = out[:n-1]}
	if len(out) > seg {q.sense(out[seg:])}
	if n := len(out); n > 0 && !(out[n-1].Kind == format.Op && out[n-1].Text == ".") {out = append(out, format.Value{Kind: format.Op, Text: "."})}
	attrs, lastObj, seg = nil, -1, len(out)}
for _, w := range q.transTokens(b.Text) {
	if w == "." {end(); if !dot {si++}; dot = true; continue}
	dot = false
	c, name := q.classify(w, d)
	if c == "" && !ask {
		sent := ""
		if si < len(sents) {sent = sents[si]}
		if q.theme != "" {q.incog(w, sent)}
		out = append(out, format.Value{Kind: format.Term, Text: "?" + w}); continue}
	if c == "" && !skip[w] {
		ans := q.choose("терм «"+w+"» не распознан: к какому словарю отнести? ("+q.theme+" — объект, концепт темы; preposit — препозиция или её определение; numer — числительное; xdict — шум; ✕ — пропустить)", opts)
		switch ans {
		case q.theme: ans = "thema:" + format.Capital(w)}
		if c, name = q.learn(w, ans, d); c == "" {skip[w] = true}}
	switch c {
	case "thema":
		if lastObj >= 0 && lastObj == len(out)-1 {attrs = append(strings.Split(out[lastObj].Text, "."), attrs...); out = out[:lastObj]}
		out = append(out, format.Value{Kind: format.Term, Text: strings.Join(append([]string{name}, attrs...), ".")})
		if len(attrs) > 0 {out[len(out)-1].Kind = format.Field}
		attrs, lastObj = nil, len(out)-1
	case "numer": if vs, err := format.Parse(name); err == nil && len(vs) == 1 {out = append(out, vs[0])}
	case "preposit": out = append(out, format.Value{Kind: format.Term, Text: w})
	case "defnt": out = append(out, format.Value{Kind: format.Op, Text: ":"})
	case "number": if vs, err := format.Parse(w); err == nil && len(vs) == 1 {out = append(out, vs[0])}}}
end()
if n := len(out); n > 0 && out[n-1].Kind == format.Op && out[n-1].Text == "." {out = out[:n-1]}
return format.Value{Kind: format.Array, Items: out}, true }
```
[[Capital]] [[Classify]] [[ConceptIndex]] [[Dicts]] [[Incog]] [[Kind]] [[Learn]] [[Medium]] [[Parse]] [[Sense]] [[ThemaDir]] [[TransSentences]] [[TransTokens]] [[Value]]