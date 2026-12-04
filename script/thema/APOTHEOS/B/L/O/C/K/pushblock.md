```
// pushBlock: блок узлами — запись
func (in *Interp) pushBlock(bn *blockNode, env *Env) { in.push(opBlock, env).bn = bn }
```
[[BlockNode]] [[Env]] [[Interp]] [[OpBlock]] [[Push]]