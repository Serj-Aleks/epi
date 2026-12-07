```
// epicPath: путь файла концепта p от папки script — Taxon: File и одна папка; не код script (epicGlobs) — пусто
func epicPath(p string) string {
tx := disp.ReadLink(p, "Taxon")
if !format.Has(tx, "File") {return ""}
dirs := format.Without(tx, "File")
if len(dirs) != 1 {return ""}
stem := strings.ToLower(strings.TrimSuffix(filepath.Base(p), ".uic"))
i := strings.LastIndex(stem, "-")
if i <= 0 {return ""}
dir := strings.ToLower(dirs[0])
if dir == "script" {dir = ""}
rel := path.Join(dir, stem[:i]+"."+stem[i+1:])
for _, g := range epicGlobs {if ok, _ := path.Match(g, rel); ok {return rel}}
return "" }
```
[[EpicGlobs]] [[Has]] [[ReadLink]] [[Without]]
