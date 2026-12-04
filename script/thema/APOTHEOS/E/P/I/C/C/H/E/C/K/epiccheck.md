```
// epicCheck: собрать код из темы idx и сверить с файлами папки script dir — расхождения, собранные файлы (путь → текст) и части
func epicCheck(idx map[string]string, dir string) ([]string, map[string]string, map[string][]epicSeg) {
var out []string
seen := map[string]bool{}
files, segs := map[string]string{}, map[string][]epicSeg{}
for _, p := range idx {
	text, rel, ss, err := epicFile(idx, p)
	if rel == "" {continue}
	seen[rel] = true
	if err == nil {files[rel], segs[rel] = text, ss; err = epicSame(text, filepath.Join(dir, rel))}
	if err != nil {out = append(out, rel+": "+err.Error())}}
for _, rel := range epicSources(dir) {if !seen[rel] {out = append(out, rel+": нет концепта файла")}}
return out, files, segs }
```
[[EpicFile]] [[EpicSame]] [[EpicSeg]] [[EpicSources]]
