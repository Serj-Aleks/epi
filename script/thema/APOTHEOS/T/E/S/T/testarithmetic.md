```
func TestArithmetic(t *testing.T) {
expect(t, map[string]string{
	`( 2 + 3 )`:           "5",
	`2 + 3`:               "5",
	`7 - 10`:              "-3",
	`- 4`:                 "-4",
	`6 * 7`:               "42",
	`7 / 2`:               "3.5",
	`1.5 + 1`:             "2.5",
	`( 2 + 3 ) * 4`:       "20",
	`10 > 3`:              "@true",
	`3 >= 4`:              "@false",
	`"a" = "A"`:           "@true",
	`2 <> 2.0`:            "@false",
	`X.A : 5 . X.A * X.A`: "25",}) }
```
[[Expect]]