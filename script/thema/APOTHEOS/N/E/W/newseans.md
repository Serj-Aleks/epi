```
// newSeans: открыть сеанс — имя даёт системный фрейм Novus (seans-<сегодня>.epi); в тот же день сеанс продолжается; открытый в теме сеанс один — прочие открытые закрываются (closeOthers)
func (q *Medium) newSeans() error {
v, err := q.core.Invoke("Novus", []format.Value{{Kind: format.Integer, Text: "0"}}, q.cenv)
if err != nil || v.Kind != format.String {return fmt.Errorf("системный фрейм Novus (имя сеанса) не ответил: %v", err)}
name := v.Text
if err := q.closeOthers(name); err != nil {return err}
if st, err := arca.Info(q.seans(name)); err == nil {if st.Mode().Perm()&0200 == 0 {return fmt.Errorf("сеанс %s сегодня уже закрыт; его можно открыть для чтения", name)}} else if err := arca.Write(q.seans(name), nil); err != nil {return err}; return q.switchTo(name) }
```
[[CloseOthers]] [[Info]] [[Invoke]] [[Kind]] [[Medium]] [[Seans]] [[SwitchTo]] [[Value]] [[Write]]
