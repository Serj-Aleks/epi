```
[ Pars.In : [ X ] ] -> @none
[ Pars : [ ( Pars.X > 0 ) -> "plus" ] ] -> @none
[ Posit.In : [ A B ] ] -> @none
[ Posit : [ ( Posit.A > 0 ) -> ( Posit.A * 100 ) ] ] -> @none
[ Omnis.In : [ A B ] ] -> @none
[ Omnis : [ ( Omnis.A > 0 ) -> 1 . 0 ] ] -> @none
[ Pars [ -1 ] ] -> @none
[ pp : [ Posit + ] ] -> @none
[ 3 pp 2 ] -> 300
[ -3 pp 2 ] -> -1
[ qq : [ + Posit ] ] -> @none
[ 3 qq 2 ] -> 5
[ pr : [ Pars - ] ] -> @none
[ pr 5 ] -> "plus"
[ pr -5 ] -> 5
[ om : [ Omnis + ] ] -> @none
[ -3 om 2 ] -> 0
[ su : [ + ] ] -> @none
[ 2 su 3 ] -> 5
[ ps : plus ] -> @none
[ plus : + ] -> @none
[ ch : [ Posit plus ] ] -> @none
[ -3 ch 2 ] -> -1
[ nn : [ Pars ] ] -> @none
[ nn -1 ] -> notintrprt "не интерпретирует такие аргументы"
[ nn { X : 1 } ] -> notintrprt "цепочка"
[ bad : [ 5 ] ] -> notintrprt "в цепочке"
[ bd : [ Nemo ] ] -> @none
[ 1 bd 2 ] -> notintrprt "не фрейм с ролями In"
[ dupla : [ X * 2 ] ] -> notintrprt "в цепочке"
```