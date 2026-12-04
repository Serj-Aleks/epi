```
// RunVals: Run уже разобранных значений (загрузка фреймов из моделей — без текста)
func (in *Interp) RunVals(vs []format.Value, env *Env) (format.Value, error) {
in.Used = nil
in.steps, in.allowed = 0, in.Limit
v, _, err := in.block(vs, env); return v, err }
```
[[Block]] [[Env]] [[Interp]] [[Value]]
