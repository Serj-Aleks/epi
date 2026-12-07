```
// sdictName: имя по файлу sdict — интерпретатор со строчной, как пишется (arifm), фрейм — с прописной (Sdir)
func (q *Medium) sdictName(p string) string {
if f := q.in.FrameOf(strings.TrimSuffix(filepath.Base(p), ".uic")); f != nil && q.inSdict(p) {return f.Name}; return disp.ConceptName(p, "") }
```
[[ConceptName]] [[FrameOf]] [[InSdict]] [[Medium]]