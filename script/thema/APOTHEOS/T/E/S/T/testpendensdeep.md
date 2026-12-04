```
// TestPendensDeep: вопрос на дне рекурсии глубиной 1000 — моделей снимка больше 5832, индекс длиннее трёх знаков
func TestPendensDeep(t *testing.T) {
defs := []string{`Altus.In : [ N ] . Altus : [ ( Altus.N = 0 ) -> ( Zh . 0 ) . ( 1 + Altus [ ( Altus.N - 1 ) ] ) ]`}
if w := pendCheck(t, 1000000, defs, `P.R : ( Altus [ 1000 ] ) . P.R`, 1); w <= 3 {t.Errorf("индекс снимка — %d знака, ожидалось больше трёх", w)} }
```
[[PendCheck]]