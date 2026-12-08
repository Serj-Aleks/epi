```
// diesNow: сегодня в шапке — день года и день от нулевого дня Nuld записью Гаусса (Gdata); Nuld — для подсказки; не вычислилось — ошибка
func (q *Medium) diesNow() map[string]any {
nd := nuldDefault
if v, ok := epiParam(q.statePath(), nuldName); ok && len(v) == 1 {nd = v[0].Text}
none := format.Value{Kind: format.Literal, Text: "@none"}
v, err := q.core.Invoke("Gdata", []format.Value{none, none, none}, q.cenv)
if err != nil {return map[string]any{"nuld": nd, "err": err.Error()}}
if v.Kind != format.Array || len(v.Items) != 2 {return map[string]any{"nuld": nd, "err": "Gdata: не [ день года  день от Nuld ]"}}; return map[string]any{"nuld": nd, "g": []string{v.Items[0].Text, v.Items[1].Text}} }
```
[[EpiParam]] [[Invoke]] [[Kind]] [[Medium]] [[NuldName]] [[StatePath]] [[Value]]
