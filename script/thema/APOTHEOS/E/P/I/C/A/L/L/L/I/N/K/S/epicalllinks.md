```
// epicAllLinks: связи концептов кода — Go (epicLinks) и js (epicLinksJS)
func epicAllLinks(files map[string]string, segs map[string][]epicSeg) map[string][]string {
ls := epicLinks(files, segs)
for k, v := range epicLinksJS(files, segs) {ls[k] = v}
return ls }
```
[[EpicLinks]] [[EpicLinksJS]] [[EpicSeg]]
