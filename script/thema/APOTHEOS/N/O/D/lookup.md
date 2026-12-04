```
// lookup: связь имени, как env.find; ближайший контекст смотрится всегда, дальше — запомненное, пока версия и контекст-родитель те же
func lookup(l *look, key string, env *Env) *binding {
if b, ok := env.own(key); ok {return b}
p, v := env.parent, defVer.Load()
if l.ver == v && l.from == p {return l.b}
var b *binding
for c := p; c != nil; c = c.parent {if x, ok := c.own(key); ok {b = x; break}}
l.ver, l.from, l.b = v, p, b; return b }
```
[[Binding]] [[DefVer]] [[Env]] [[Look]] [[Own]]
