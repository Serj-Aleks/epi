```
// Связывание без вычисления: живая формула и определение препозиции
func TestBinding(t *testing.T) {
expect(t, map[string]string{
	`F.A : 1 . F.B : F.A + 10 . F.A : 5 . F.B`:   "15",
	`F.A : 1 . F.B : (F.A + 10) . F.A : 5 . F.B`: "11",}) }
```
[[Expect]]