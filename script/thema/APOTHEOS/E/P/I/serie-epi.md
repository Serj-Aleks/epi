```
[ "Num-js" index "-" ] -> 4
[ "угол" index "л" ] -> 4
[ "угол" index "x" ] -> 0
[ [ "A" "B" "C" ] index "B" ] -> 2
[ "a,b,c" quant "," ] -> [ "a" "b" "c" ]
[ "abc" quant "" ] -> [ "a" "b" "c" ]
[ [ "a" "b" ] combi "/" ] -> "a/b"
[ [] combi "/" ] -> ""
[ clear "  Ум  " ] -> "Ум"
[ "a-b-c" mutnt [ "-" "/" ] ] -> "a/b/c"
[ divrg "Угол" ] -> "УГОЛ"
[ nitxt 42 ] -> "42"
[ txnin "42" ] -> 42
[ txnin " 1.5 " ] -> 1.5
[ ( txnin "40" ) + 2 ] -> 42
[ txnin "abc" ] -> notintrprt "не интерпретирует"
[ [ "a" 1 ] combi "/" ] -> notintrprt "не интерпретирует"
[ Dispos [ [ "Ren" "Rel" "Reg" "Rek" "Ret" "Rep" ] [ "REP" ] ] ] -> [ "Rep" "Ren" "Rel" "Reg" "Rek" "Ret" ]
[ Dispos [ [ "A" "B" "C" ] [ "c" "x" "a" "c" ] ] ] -> [ "C" "A" "B" ]
[ Dispos [ [ "A" "B" ] [] ] ] -> [ "A" "B" ]
[ Synom [ "A" [ "C" ] [ "B" "x" ] [ [ "A" "A" [ "B" "x" ] ] [ "B" "B" [ "D" ] ] [ "C" "C" [ "A" ] ] [ "D" "D" [ "B" ] ] [ "x" @none [] ] ] ] ] -> [ [ "C" [] ] [ "A" [ "B" "D" "x" ] ] [ "B" [ "A" "D" ] ] [ "D" [ "A" "B" ] ] ]
[ Prob [ "Тема" ] ] -> @none
[ Prob [ "тема" ] ] -> "имя темы пишется с прописной буквы (объект)"
[ Prob [ "Две темы" ] ] -> "в имени темы — пробел или недопустимый знак"
[ Prob [ "" ] ] -> "имя темы пусто"
```