```
// scrinFrame: фрейм scrin; lecfl — текст файла (нет файла — @none), notfl — записать (папки создаются), clsfl — файл закрыт для записи (только чтение: @true; нет файла — отказ), ctlog — имена в папке
// (у папок «/» в конце; нет папки — @none), migrt — переместить (занятое место — отказ), likvd — убрать пустую папку (непустая, файл, нет папки — отказ)
func (in *Interp) scrinFrame() *Frame {
str := func(s string) format.Value {return format.Value{Kind: format.String, Text: s}}
k := map[string]Prep{
	"lecfl": func(a, b *format.Value) (format.Value, bool) {
		if a != nil {return none, false}
		p, ok := in.scrinPath(b, false)
		if !ok {return none, false}
		t, err := os.ReadFile(p)
		if os.IsNotExist(err) {return none, true}
		if err != nil {in.RawErr = err; return none, false}; return str(string(t)), true},
	"notfl": func(a, b *format.Value) (format.Value, bool) {
		t, ok := text(b)
		if !ok {return none, false}
		p, ok := in.scrinPath(a, true)
		if !ok {return none, false}
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {in.RawErr = err; return none, false}
		if err := os.WriteFile(p+".tmp", []byte(t), 0644); err != nil {in.RawErr = err; return none, false}
		if err := os.Rename(p+".tmp", p); err != nil {in.RawErr = err; return none, false}; return format.Value{Kind: format.Literal, Text: "@true"}, true},
	"clsfl": func(a, b *format.Value) (format.Value, bool) {
		if a != nil {return none, false}
		p, ok := in.scrinPath(b, false)
		if !ok {return none, false}
		st, err := os.Stat(p)
		if err != nil || st.IsDir() {in.RawErr = fmt.Errorf("scrin: «%s» — такого файла нет", b.Text); return none, false}
		return format.Value{Kind: format.Literal, Text: map[bool]string{true: "@true", false: "@false"}[st.Mode().Perm()&0200 == 0]}, true},
	"ctlog": func(a, b *format.Value) (format.Value, bool) {
		if a != nil {return none, false}
		p, ok := in.scrinPath(b, false)
		if !ok {return none, false}
		es, err := os.ReadDir(p)
		if os.IsNotExist(err) {return none, true}
		if err != nil {in.RawErr = err; return none, false}
		out := format.Value{Kind: format.Array, Items: []format.Value{}}
		for _, e := range es {n := e.Name(); if e.IsDir() {n += "/"}; out.Items = append(out.Items, str(n))}; return out, true},
	"migrt": func(a, b *format.Value) (format.Value, bool) {
		from, ok := in.scrinPath(a, true)
		if !ok {return none, false}
		to, ok := in.scrinPath(b, true)
		if !ok {return none, false}
		if _, err := os.Stat(from); err != nil {in.RawErr = fmt.Errorf("scrin: «%s» — такого файла или папки нет", a.Text); return none, false}
		if _, err := os.Stat(to); err == nil {in.RawErr = fmt.Errorf("scrin: «%s» уже есть", b.Text); return none, false}
		if err := os.MkdirAll(filepath.Dir(to), 0755); err != nil {in.RawErr = err; return none, false}
		if err := os.Rename(from, to); err != nil {in.RawErr = err; return none, false}; return format.Value{Kind: format.Literal, Text: "@true"}, true},
	"likvd": func(a, b *format.Value) (format.Value, bool) {
		if a != nil {return none, false}
		p, ok := in.scrinPath(b, true)
		if !ok {return none, false}
		if st, err := os.Stat(p); err != nil || !st.IsDir() {in.RawErr = fmt.Errorf("scrin: «%s» — такой папки нет; likvd убирает только пустую папку", b.Text); return none, false}
		if es, _ := os.ReadDir(p); len(es) > 0 {in.RawErr = fmt.Errorf("scrin: «%s» не пуста — likvd убирает только пустую папку", b.Text); return none, false}
		if err := os.Remove(p); err != nil {in.RawErr = err; return none, false}; return format.Value{Kind: format.Literal, Text: "@true"}, true},}
return &Frame{Name: "scrin", Kernel: k} }
```
[[Frame]] [[Interp]] [[Kind]] [[None]] [[Prep]] [[ScrinPath]] [[Text]] [[Value]]