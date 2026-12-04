```
// фрейм-объект с прописной — аппликация по имени
func TestFrames(t *testing.T) {
expect(t, map[string]string{
	"dupla : [ X * 2 ]\nF.N : 4\ndupla { X : F.N + 1 }": "10",
	`Dubl : [ X * 2 ] . Dubl { X : 21 }`:              "42",}) }
```
[[Expect]]