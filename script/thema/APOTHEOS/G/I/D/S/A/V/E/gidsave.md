```
// gidSave: наибольший выданный Gid — в state.epi (Gidmax)
func (q *Medium) gidSave() error {
if q.gidMax < 0 {return nil}
g, err := q.gauss(q.gidMax, gidWidth)
if err != nil {return err}; return writeEpiParam(q.statePath(), gidMaxName, []format.Value{{Kind: format.String, Text: g}}) }
```
[[Gauss]] [[GidMaxName]] [[GidWidth]] [[Kind]] [[Medium]] [[StatePath]] [[Value]] [[WriteEpiParam]]
