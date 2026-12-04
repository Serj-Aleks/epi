```
// slots: слоты модели разобранными (разбор — один раз; модель из записи — уже разобрана)
func (m *Model) slots() ([]format.Value, []format.Value, error) {
if m.lv == nil && m.L != "" {v, err := format.Parse(m.L); if err != nil {return nil, nil, err}; m.lv = v}
if m.rv == nil && m.R != "" {v, err := format.Parse(m.R); if err != nil {return nil, nil, err}; m.rv = v}; return m.lv, m.rv, nil }
```
[[Model]] [[Parse]] [[Value]]
