```
// TestPendens: на каждом вопросе — снимок и «перезапуск»: продолжение даёт то же, что выполнение без перерыва
func TestPendens(t *testing.T) { pendCheck(t, 100000, pendDefs(), pendProg, 8) }
```
[[PendCheck]] [[PendDefs]] [[PendProg]]