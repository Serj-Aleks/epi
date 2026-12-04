```
// exprNode: ( … ) — блок вычисляется сейчас; arr — [ … ] правым слотом модели, в своём контексте
type exprNode struct {
	b   *blockNode
	arr bool}
```
[[BlockNode]]