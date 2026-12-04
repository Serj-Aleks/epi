```
type reader struct{ vs []format.Value; raw map[string]func(format.Value) (format.Value, bool) } // raw — препозиции с невычисляемым операндом (Interp.Raw)
```
[[Value]]