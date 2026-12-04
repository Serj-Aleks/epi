```
// scrinPath: путь внутри Root; абсолютный, с «..» или вне thema/ при записи — отказ с причиной
func (in *Interp) scrinPath(v *format.Value, write bool) (string, bool) {
p, ok := text(v)
if !ok {return "", false}
fail := func(why string) (string, bool) {in.RawErr = fmt.Errorf("scrin: «%s» — %s", p, why); return "", false}
switch {
case in.Root == "": return fail("файлы недоступны: папка данных не задана")
case p == "" || filepath.IsAbs(p) || strings.HasPrefix(p, "/"): return fail("путь пишется от папки данных, без «/» в начале")
case strings.Contains("/"+p+"/", "/../"): return fail("«..» в пути не допускается")
case write && !strings.HasPrefix(p+"/", "thema/"): return fail("писать, перемещать и убирать можно только в темах — путь начинается с thema/")}; return filepath.Join(in.Root, filepath.FromSlash(p)), true }
```
[[Interp]] [[Text]] [[Value]]