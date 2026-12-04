```
// situation: новая ситуация «a p b» — модель концепта name «l- номер» / «r- a p b», номер на единицу больше наибольшего в теме
func (q *Medium) situation(name, a, p, b string) error {
cp := q.cidx[strings.ToLower(name)]
if cp == "" {return fmt.Errorf("концепта %s в теме нет", name)}
if a == "" || p == "" || b == "" || strings.ContainsAny(a+p+b, " \t") {return fmt.Errorf("ситуация — три слова: объект, препозиция, объект")}
if vs, err := format.Parse(a + " " + p + " " + b); err != nil || len(vs) != 3 {return fmt.Errorf("ситуация — три слова: объект, препозиция, объект")}
next := 1
for _, x := range q.cidx {
	ms, _, err := readModelsAt(x)
	if err != nil {continue}
	for _, r := range disp.SitusRows(ms) {if n, err := strconv.Atoi(r[0]); err == nil && n >= next {next = n + 1}}}
ms, legacy, err := readModelsAt(cp)
if err != nil {return err}
return q.writeModels(cp, append(ms, disp.Model{L: strconv.Itoa(next), R: a + " " + p + " " + b}), legacy) }
```
[[Medium]] [[Model]] [[Parse]] [[ReadModelsAt]] [[SitusRows]] [[WriteModels]]
