```
// EpicCheck: собрать код из темы idx и сверить с файлами папки script dir
func EpicCheck(idx map[string]string, dir string) EpicRes {
r := EpicRes{Files: map[string]string{}, Segs: map[string][]epicSeg{}, Whole: true}
seen := map[string]bool{}
for _, p := range idx {
	text, rel, ss, err := epicFile(idx, p)
	if rel == "" {continue}
	seen[rel] = true
	if err != nil {r.Out, r.Whole = append(r.Out, rel+": "+err.Error()), false; continue}
	r.Files[rel], r.Segs[rel] = text, ss
	if err := epicSame(text, filepath.Join(dir, rel)); err != nil {r.Out, r.Changed = append(r.Out, rel+": "+err.Error()), append(r.Changed, rel)}}
for _, rel := range epicSources(dir) {if !seen[rel] {r.Out, r.Whole = append(r.Out, rel+": нет концепта файла"), false}}
sort.Strings(r.Changed); return r }
```
[[EpicFile]] [[EpicRes]] [[EpicSame]] [[EpicSeg]] [[EpicSources]]
