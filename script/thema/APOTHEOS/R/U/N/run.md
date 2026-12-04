```
// Run: прочитать текст и интерпретировать в контексте env (лимит шагов — на одну интерпретацию)
func (in *Interp) Run(text string, env *Env) (format.Value, error) {
in.Used = nil
in.steps, in.allowed = 0, in.Limit
vs, err := format.Parse(text)
if err != nil {return none, err}
v, _, err := in.block(vs, env); return v, err }
```
[[Block]] [[Env]] [[Interp]] [[None]] [[Parse]] [[Value]]