```
// compiled: шаблон, разобранный один раз (patterns)
func compiled(s string) (*regexp.Regexp, bool) {
if re, ok := patterns.Load(s); ok {return re.(*regexp.Regexp), true}
re, err := regexp.Compile(s)
if err != nil {return nil, false}
patterns.Store(s, re); return re, true }
```
[[Patterns]]