```
// pushCall: вызов фрейма — запись opCall
func (in *Interp) pushCall(name string, frame *binding, args format.Value, env *Env) {
k := in.push(opCall, env)
k.name, k.fr, k.va, k.local, k.keep, k.olds, k.vacant = name, frame, args, false, nil, nil, false }
```
[[Binding]] [[Env]] [[Interp]] [[OpBlock]] [[Push]] [[Value]]
