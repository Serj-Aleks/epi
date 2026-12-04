```
// blockNode: блок — одно значение (one) или предикации по порядку; vs — исходные значения (снимок пишет блок текстом)
type blockNode struct {
	vs    []format.Value
	one   nodus
	preds []predNode}
```
[[Nodus]] [[PredNode]] [[Value]]