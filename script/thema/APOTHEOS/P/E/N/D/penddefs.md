```
// pendDefs: фреймы, у которых на каждом уровне вопрос (нераспознанный терм): сравнение для order, замена для vecsl, рекурсия с ( )-аргументом, Ex, recur, определение препозиции через фрейм
func pendDefs() []string { return []string{
	`Lt.In : [ A B ] . Lt : [ Za . Lt.A < Lt.B ]`,
	`Ampla.In : [ M ] . Ampla : [ Zb . ( "<" cnctn Ampla.M ) ]`,
	`Factorialis.In : [ N ] . Factorialis : [ ( Factorialis.N <= 1 ) -> ( Zc . 1 ) . ( Factorialis.N * Factorialis [ ( Factorialis.N - 1 ) ] ) ]`,
	`Summa.In : [ L ] . Summa.Ex : S . Summa : [ Summa.S : 0 . recur { In : Summa.L As : Summa.X Corpus : [ Zd . Summa.S : ( Summa.S + Summa.X ) ] } ]`,
	`Plus.In : [ A B ] . Plus : [ Ze . Plus.A + Plus.B ] . pl : Plus`} }
```