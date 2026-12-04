```
// serieFrame: фрейм serie; N — целое не меньше 0 (у elmnt — номер с 1), N больше длины — front весь ряд, post пусто, elmnt @none;
// у строки dstnz, front, post, elmnt, cnctn — без разбора на литеры-значения
func serieFrame() *Frame {
count := func(b *format.Value) (int, bool) {f, integer, ok := num(b); return int(f), ok && integer && f >= 0}
cut := func(head bool) Prep {return func(a, b *format.Value) (format.Value, bool) {
		if a != nil && (a.Kind == format.String || a.Kind == format.LongString) {n, ok := count(b); if !ok {return none, false}; i := len(a.Text); for k := range a.Text {if n == 0 {i = k; break}; n--}; if head {return format.Value{Kind: format.String, Text: a.Text[:i]}, true}; return format.Value{Kind: format.String, Text: a.Text[i:]}, true}
		items, str, ok := serieOf(a)
		n, okb := count(b)
		if !ok || !okb {return none, false}
		n = min(n, len(items))
		if head {return serieVal(items[:n], str), true}; return serieVal(items[n:], str), true}}
k := map[string]Prep{
	"dstnz": func(a, b *format.Value) (format.Value, bool) {
		if a == nil && b != nil && (b.Kind == format.String || b.Kind == format.LongString) {return format.Value{Kind: format.Integer, Text: strconv.Itoa(utf8.RuneCountInString(b.Text))}, true}
		items, _, ok := serieOf(b)
		if a != nil || !ok {return none, false}; return format.Value{Kind: format.Integer, Text: strconv.Itoa(len(items))}, true},
	"front": cut(true),
	"post":  cut(false),
	"elmnt": func(a, b *format.Value) (format.Value, bool) {
		if a != nil && (a.Kind == format.String || a.Kind == format.LongString) {n, ok := count(b); if !ok || n < 1 {return none, false}; for _, r := range a.Text {if n--; n == 0 {return format.Value{Kind: format.String, Text: string(r)}, true}}; return none, true}
		items, _, ok := serieOf(a)
		n, okb := count(b)
		if !ok || !okb || n < 1 {return none, false}
		if n > len(items) {return none, true}; return items[n-1], true},
	"cnctn": func(a, b *format.Value) (format.Value, bool) {
		if a != nil && b != nil && (a.Kind == format.String || a.Kind == format.LongString) && (b.Kind == format.String || b.Kind == format.LongString) {return format.Value{Kind: format.String, Text: a.Text + b.Text}, true}
		if a != nil && b != nil && a.Kind == format.Array {its := make([]format.Value, 0, len(a.Items)+max(len(b.Items), 1)); its = append(its, a.Items...); if b.Kind == format.Array {its = append(its, b.Items...)} else {its = append(its, *b)}; return format.Value{Kind: format.Array, Items: its}, true}
		x, xs, oka := serieOf(a)
		if !oka {return none, false}
		if y, ys, okb := serieOf(b); okb && xs == ys {return serieVal(append(append([]format.Value{}, x...), y...), xs), true}
		if xs || b == nil {return none, false}; return serieVal(append(append([]format.Value{}, x...), *b), false), true},
	"index": func(a, b *format.Value) (format.Value, bool) {
		if a == nil || b == nil {return none, false}
		if a.Kind == format.Array {for i, it := range a.Items {if congr(it, *b) {return format.Value{Kind: format.Integer, Text: strconv.Itoa(i + 1)}, true}}; return format.Value{Kind: format.Integer, Text: "0"}, true}
		s, oka := text(a); t, okb := text(b)
		if !oka || !okb {return none, false}
		i := strings.Index(s, t)
		if i >= 0 {i = utf8.RuneCountInString(s[:i]) + 1} else {i = 0}; return format.Value{Kind: format.Integer, Text: strconv.Itoa(i)}, true},
	"quant": func(a, b *format.Value) (format.Value, bool) {
		s, oka := text(a); t, okb := text(b)
		if !oka || !okb {return none, false}
		out := format.Value{Kind: format.Array, Items: []format.Value{}}
		for _, p := range strings.Split(s, t) {out.Items = append(out.Items, format.Value{Kind: format.String, Text: p})}; return out, true},
	"combi": func(a, b *format.Value) (format.Value, bool) {
		t, ok := text(b)
		if a == nil || a.Kind != format.Array || !ok {return none, false}
		var ps []string
		for i := range a.Items {p, ok := text(&a.Items[i]); if !ok {return none, false}; ps = append(ps, p)}; return format.Value{Kind: format.String, Text: strings.Join(ps, t)}, true},
	"clear": func(a, b *format.Value) (format.Value, bool) {
		s, ok := text(b)
		if a != nil || !ok {return none, false}; return format.Value{Kind: format.String, Text: strings.TrimSpace(s)}, true},
	"mutnt": func(a, b *format.Value) (format.Value, bool) {
		s, ok := text(a)
		if !ok || b == nil || b.Kind != format.Array || len(b.Items) != 2 {return none, false}
		o, oka := text(&b.Items[0]); n, okb := text(&b.Items[1])
		if !oka || !okb || o == "" {return none, false}; return format.Value{Kind: format.String, Text: strings.ReplaceAll(s, o, n)}, true},
	"divrg": func(a, b *format.Value) (format.Value, bool) {
		s, ok := text(b)
		if a != nil || !ok {return none, false}; return format.Value{Kind: format.String, Text: strings.ToUpper(s)}, true},
	"nitxt": func(a, b *format.Value) (format.Value, bool) {
		if a != nil || b == nil || (b.Kind != format.Integer && b.Kind != format.Decimal && b.Kind != format.Date && b.Kind != format.Time) {return none, false}; return format.Value{Kind: format.String, Text: b.Text}, true},
	"txnin": func(a, b *format.Value) (format.Value, bool) {
		s, ok := text(b)
		if a != nil || !ok {return none, false}
		s = strings.TrimSpace(s)
		if _, err := strconv.Atoi(s); err == nil {return format.Value{Kind: format.Integer, Text: s}, true}
		if f, err := strconv.ParseFloat(s, 64); err == nil {return format.Value{Kind: format.Decimal, Text: strconv.FormatFloat(f, 'f', -1, 64)}, true}; return none, false},
	"reduc": func(a, b *format.Value) (format.Value, bool) {return none, false},
	"order": func(a, b *format.Value) (format.Value, bool) {return none, false},
	"cnvrg": func(a, b *format.Value) (format.Value, bool) {
		if a != nil || b == nil || (b.Kind != format.String && b.Kind != format.LongString) {return none, false}; return format.Value{Kind: format.String, Text: strings.ToLower(b.Text)}, true},}
return &Frame{Name: "serie", Kernel: k} }
```
[[Congr]] [[Frame]] [[Kind]] [[None]] [[Num]] [[Prep]] [[SerieOf]] [[SerieVal]] [[Text]] [[Value]]
