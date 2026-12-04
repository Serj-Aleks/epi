```
[ Maximum.In : [ A B ] ] -> @none
[ Maximum : [ ( Maximum.A >= Maximum.B ) -> Maximum.A . Maximum.B ] ] -> @none
[ max : Maximum ] -> @none
[ 7 max 3 ] -> 7
[ 2 max 9 ] -> 9
[ ( 1 + 2 ) max ( 2 * 2 ) ] -> 4
[ ( 7 max 3 ) max 10 ] -> 10
[ maximus : max ] -> @none
[ 4 maximus 5 ] -> 5
[ Maximum [ 7 3 ] ] -> 7
[ Opposit.In : [ X ] . Opposit : [ 0 - Opposit.X ] . neg : Opposit ] -> @none
[ neg 5 ] -> -5
[ 3 neg 4 ] -> mistk "подано значений 2, ролей 1"
[ Duplum : [ 1 ] . dupl : Duplum ] -> @none
[ 3 dupl 4 ] -> notintrprt "у фрейма с ролями In"
[ Minimum.In : [ A B ] ] -> @none
[ Minimum : [ ( Minimum.A <= Minimum.B ) -> Minimum.A . Minimum.B ] ] -> @none
[ min : Minimum ] -> @none
[ 7 min 3 ] -> 3
[ 2 min 9 ] -> 2
[ ( 7 max 3 ) min 5 ] -> 5
[ ( 2 min 9 ) max ( 4 min 8 ) ] -> 4
```