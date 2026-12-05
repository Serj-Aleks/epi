```
// epicCheck: собрать код из темы idx и сверить с файлами папки script dir
func epicCheck(idx map[string]string, dir string) epicRes {
r := epicRes{files: map[string]string{}, segs: map[string][]epicSeg{}, whole: true}
seen := map[string]bool{}
for _, p := range idx {
	text, rel, ss, err := epicFile(idx, p)
	if rel == "" {continue}
	seen[rel] = true
	if err != nil {r.out, r.whole = append(r.out, rel+": "+err.Error()), false; continue}
	r.files[rel], r.segs[rel] = text, ss
	if err := epicSame(text, filepath.Join(dir, rel)); err != nil {r.out, r.changed = append(r.out, rel+": "+err.Error()), append(r.changed, rel)}}
for _, rel := range epicSources(dir) {if !seen[rel] {r.out, r.whole = append(r.out, rel+": нет концепта файла"), false}}
sort.Strings(r.changed); return r }
```
[[EpicFile]] [[EpicRes]] [[EpicSame]] [[EpicSeg]] [[EpicSources]]
