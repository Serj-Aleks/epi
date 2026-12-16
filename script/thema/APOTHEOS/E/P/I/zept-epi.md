```
[ Symbol.In : [ X ] ] -> @none
[ Symbol : [ ( Symbol.X > 0 ) -> "plus" ] ] -> @none
[ Positiv.In : [ A B ] ] -> @none
[ Positiv : [ ( Positiv.A > 0 ) -> ( Positiv.A * 100 ) ] ] -> @none
[ Omnis.In : [ A B ] ] -> @none
[ Omnis : [ ( Omnis.A > 0 ) -> 1 . 0 ] ] -> @none
[ Symbol [ -1 ] ] -> @none
[ prior : [ Positiv + ] ] -> @none
[ 3 prior 2 ] -> 300
[ -3 prior 2 ] -> -1
[ poster : [ + Positiv ] ] -> @none
[ 3 poster 2 ] -> 5
[ sign : [ Symbol - ] ] -> @none
[ sign 5 ] -> "plus"
[ sign -5 ] -> 5
[ sempt : [ Omnis + ] ] -> @none
[ -3 sempt 2 ] -> 0
[ plus : + ] -> @none
[ sol : [ plus ] ] -> @none
[ 2 sol 3 ] -> 5
[ nemo : [ Symbol ] ] -> @none
[ nemo -1 ] -> notintrprt "не интерпретирует такие аргументы"
[ nemo { X : 1 } ] -> notintrprt "цепочка"
[ mstk-list : [ 5 ] ] -> notintrprt "в цепочке"
[ mstk-list : [ X * 2 ] ] -> notintrprt "в цепочке"
[ mstk-list : [ Nemo ] ] -> @none
[ 1 mstk-list 2 ] -> notintrprt "не фрейм с ролями In"
```