```
// litKey: ключ литерального порядка имени — системный фрейм Lord (места литер в алфавите темы Alphabetum; пробел, «-», «,» — раньше всех, вне алфавита — в конце); ключ запоминается до обновления sdict
func (q *Medium) litKey(s string) []int {
if k, ok := q.lords[s]; ok {return k}
v, err := q.core.Invoke("Lord", []format.Value{{Kind: format.String, Text: s}}, q.cenv)
if err != nil {log.Printf("Lord %q: %v", s, err)}
k := []int{}
for _, x := range v.Items {n, _ := strconv.Atoi(x.Text); k = append(k, n)}
if q.lords == nil {q.lords = map[string][]int{}}
q.lords[s] = k; return k }
```
[[Invoke]] [[Kind]] [[Medium]] [[Value]]
