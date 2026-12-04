```
// swapBody: у фрейма имя old в моделях (тело и параметры) — новое: Old.X → New.X, Old → New (вызов, Ex, значение фрейма); clone — у клона, rename — у всех фреймов темы (swapBodies)
func (q *Medium) swapBody(path, old, name string) error {
ms, legacy, err := readModelsAt(path)
if err != nil || ms == nil {return err}
changed := false
for i := range ms {
	for _, sl := range []*string{&ms[i].L, &ms[i].R} {
		vs, err := format.Parse(*sl)
		if err != nil {continue}
		if nv := format.Canon(swapName(vs, old, name)); nv != *sl {*sl, changed = nv, true}}}
if !changed {return nil}; return q.writeModels(path, ms, legacy) }
```
[[Canon]] [[Medium]] [[Parse]] [[ReadModelsAt]] [[SwapName]] [[WriteModels]]
