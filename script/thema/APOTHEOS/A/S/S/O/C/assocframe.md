```
// assocFrame: фрейм assoc; ключ — строка ("B"), ключа нет — @none; parad — новый объект, исходный не меняется; parad — объект или пара [ K V ]; annul — новый объект без пары, ключа нет — объект как есть
func assocFrame() *Frame {
key := func(b *format.Value) (string, bool) {
	if b == nil || (b.Kind != format.String && b.Kind != format.Term) {return "", false}; return b.Text, true}
k := map[string]Prep{
	"valut": func(a, b *format.Value) (format.Value, bool) {
		kk, ok := key(b)
		if a == nil || a.Kind != format.Object || !ok {return none, false}
		for _, e := range a.Entries() {if format.SameTerm(e.Key.Text, kk) {
			if len(e.Value) == 1 {return e.Value[0], true}; return format.Value{Kind: format.Expr, Items: e.Value}, true}}; return none, true},
	"lkeis": func(a, b *format.Value) (format.Value, bool) {
		if a != nil || b == nil || b.Kind != format.Object {return none, false}
		out := format.Value{Kind: format.Array, Items: []format.Value{}}
		for _, e := range b.Entries() {out.Items = append(out.Items, format.Value{Kind: format.String, Text: e.Key.Text})}; return out, true},
	"annul": func(a, b *format.Value) (format.Value, bool) {
		kk, ok := key(b)
		if a == nil || a.Kind != format.Object || !ok {return none, false}
		out := format.Value{Kind: format.Object, Items: []format.Value{}}
		for _, e := range a.Entries() {if !format.SameTerm(e.Key.Text, kk) {out.Items = append(append(out.Items, e.Key, format.Value{Kind: format.Op, Text: ":"}), e.Value...)}}; return out, true},
	"jsnin": func(a, b *format.Value) (format.Value, bool) {
		s, ok := text(b)
		if a != nil || !ok {return none, false}
		d := json.NewDecoder(strings.NewReader(s))
		d.UseNumber()
		v, err := jsonValue(d)
		if err != nil {return none, false}; return v, true},
	"injsn": func(a, b *format.Value) (format.Value, bool) {
		if a != nil || b == nil {return none, false}
		x, ok := jsonAny(*b)
		if !ok {return none, false}
		out, err := json.MarshalIndent(x, "", "  ")
		if err != nil {return none, false}; return format.Value{Kind: format.String, Text: string(out)}, true},
	"uicin": func(a, b *format.Value) (format.Value, bool) {
		s, ok := text(b)
		if a != nil || !ok {return none, false}
		vs, err := format.Parse(s)
		if err != nil {return none, true}; return format.Value{Kind: format.Array, Items: vs}, true},
	"inuic": func(a, b *format.Value) (format.Value, bool) {
		if a != nil || b == nil {return none, false}; return format.Value{Kind: format.String, Text: b.String()}, true},
	"parad": func(a, b *format.Value) (format.Value, bool) {
		if a == nil || b == nil || a.Kind != format.Object {return none, false}
		if b.Kind == format.Array {
			kk, ok := key(func() *format.Value {if len(b.Items) == 2 {return &b.Items[0]}; return nil}())
			if !ok || kk == "" {return none, false}
			p := format.Value{Kind: format.Object, Items: []format.Value{clavis(kk), {Kind: format.Op, Text: ":"}, b.Items[1]}}; b = &p}
		if b.Kind != format.Object {return none, false}
		es := a.Entries()
		for _, n := range b.Entries() {
			found := false
			for i := range es {if format.SameTerm(es[i].Key.Text, n.Key.Text) {es[i].Value, found = n.Value, true}}
			if !found {es = append(es, n)}}
		out := format.Value{Kind: format.Object, Items: []format.Value{}}
		for _, e := range es {out.Items = append(append(out.Items, e.Key, format.Value{Kind: format.Op, Text: ":"}), e.Value...)}; return out, true},}
return &Frame{Name: "assoc", Kernel: k} }
```
[[Clavis]] [[Entries]] [[Frame]] [[JsonAny]] [[JsonValue]] [[Kind]] [[None]] [[Parse]] [[Prep]] [[SameTerm]] [[Text]] [[Value]] [[Value-String]]
