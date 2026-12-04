```
// epicLinks: связи концептов кода Go по собранным файлам files и частям segs — концепт → концепты, чьи объявления уровня пакета и методы он использует
// (поля и локальные имена — нет); типы проверяются только в пакетах epi/script, ошибки проверки не мешают; ключ — имя концепта строчными
func epicLinks(files map[string]string, segs map[string][]epicSeg) map[string][]string {
fset := token.NewFileSet()
pkgs := map[string][]*ast.File{}
for rel, text := range files {
	if !strings.HasSuffix(rel, ".go") {continue}
	if f, _ := parser.ParseFile(fset, rel, text, 0); f != nil {pkgs[path.Dir(rel)] = append(pkgs[path.Dir(rel)], f)}}
info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
done := map[string]*types.Package{}
var check func(dir string) *types.Package
check = func(dir string) *types.Package {
	if p, ok := done[dir]; ok {return p}
	done[dir] = nil
	conf := types.Config{Error: func(error) {}, Importer: epicImp(func(p string) (*types.Package, error) {
		if d, ok := strings.CutPrefix(p, "epi/script/"); ok {if x := check(d); x != nil {return x, nil}}
		return nil, fmt.Errorf("%s не проверяется", p)})}
	p, _ := conf.Check("epi/script/"+dir, fset, pkgs[dir], info)
	done[dir] = p; return p}
for dir := range pkgs {check(dir)}
owner := func(pos token.Pos) string {
	ps, name := fset.Position(pos), ""
	for _, s := range segs[ps.Filename] {if s.from <= ps.Line {name = s.name}}; return name}
set := map[string]map[string]string{}
for id, o := range info.Uses {
	if f, ok := o.(*types.Func); ok {o = f.Origin()}
	if o.Pkg() == nil || !strings.HasPrefix(o.Pkg().Path(), "epi/script/") {continue}
	if f, ok := o.(*types.Func); !(ok && f.Type().(*types.Signature).Recv() != nil) && o.Parent() != o.Pkg().Scope() {continue}
	from, to := owner(id.Pos()), owner(o.Pos())
	if from == "" || to == "" || format.SameTerm(from, to) {continue}
	k := strings.ToLower(from)
	if set[k] == nil {set[k] = map[string]string{}}
	set[k][strings.ToLower(to)] = to}
out := map[string][]string{}
for k, m := range set {
	for _, n := range m {out[k] = append(out[k], n)}
	sort.Slice(out[k], func(i, j int) bool {return strings.ToLower(out[k][i]) < strings.ToLower(out[k][j])})}
return out }
```
[[EpicImp]] [[EpicSeg]] [[SameTerm]]
