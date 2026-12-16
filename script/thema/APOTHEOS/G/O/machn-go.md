```
// epi/script/disp/machn.go
// machn: выполнение явным стеком (ks) вместо стека Go — всё, что нужно продолжить, лежит в записях (kont), а не в вызовах Go;
// узел (nodEval, nodus.go) даёт значение сразу или кладёт запись; запись выполняется по частям (ph), значение ребёнка приходит в acc
package disp
import ("errors"; "fmt"; "epi/script/format")
```
{{Loop}}
{{LoopAt}}
{{Motor}}
{{Unwind}}
{{Push}}
{{Pop}}
{{PushBlock}}
{{EvalVals}}
{{KBlock}}
{{KPrep}}
{{KernAt}}
{{KViam}}
{{Catena}}
{{KDef}}