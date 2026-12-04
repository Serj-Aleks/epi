```
// Invoke: вызов фрейма name из ядра (infra) — позиционные аргументы по ролям In, шаги с нуля, вопросов нет: нераспознанное — ошибка
func (in *Interp) Invoke(name string, args []format.Value, env *Env) (v format.Value, err error) {
b, _ := env.findFrame(name)
if b == nil {return none, fmt.Errorf("нет фрейма %s", name)}
in.Used, in.steps, in.allowed = nil, 0, in.Limit
in.caveo++
defer func() {in.caveo--; if r := recover(); r != nil {c, ok := r.(caught); if !ok {panic(r)}; v, err = none, errors.New(c.msg)}}()
return in.call(name, b, format.Value{Kind: format.Array, Items: args}, env) }
```
[[Call]] [[Caught]] [[Env]] [[FindFrame]] [[Interp]] [[Kind]] [[None]] [[Value]]
