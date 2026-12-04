```
// varr: значения блоком [ … ] в одну строку (aline)
func varr(vs []format.Value) format.Value { return format.Value{Kind: format.Array, Items: aline(vs, true)} }
```
[[Aline]] [[Kind]] [[Value]]