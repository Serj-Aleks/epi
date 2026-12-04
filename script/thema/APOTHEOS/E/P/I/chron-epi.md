```
[ 17 % 5 ] -> 2
[ -17 % 5 ] -> -2
[ 17 // 5 ] -> 3
[ 12 // 12 ] -> 1
[ 17.5 % 5 ] -> notintrprt "не интерпретирует"
[ 17 % 0 ] -> notintrprt "не интерпретирует"
[ non ( 2 > 3 ) ] -> @true
[ non @true ] -> @false
[ non 5 ] -> notintrprt "не интерпретирует"
[ ( nitxt ( nun 0 ) ) analg ''[0-9]{4}-[0-9]{2}-[0-9]{2}/[0-9]{2}:[0-9]{2}:[0-9]{2}[+-][0-9]{1,2}:[0-9]{2}'' ] -> @true
[ nun 1.5 ] -> notintrprt "не интерпретирует"
[ Period.In : [ D ] . Period.Ex : Period ] -> @none
[ Period : [ Period.P : ( Period.D quant "-" ) . Period.M : ( txnin ( Period.P elmnt 2 ) ) . Period.Y : ( ( txnin ( Period.P elmnt 1 ) ) - ( ( 14 - Period.M ) // 12 ) ) . Period.S : ( ( [ 0 3 2 5 0 3 5 1 4 6 2 4 ] elmnt Period.M ) + ( txnin ( Period.P elmnt 3 ) ) ) . Period.S : ( Period.S + ( Period.Y + ( Period.Y // 4 ) ) ) . Period.S : ( Period.S - ( Period.Y // 100 ) ) . Period.Period : ( ( Period.S + ( Period.Y // 400 ) ) % 7 ) ] ] -> @none
[ Period [ "2026-11-26" ] ] -> 4
[ Period [ "2026-01-01" ] ] -> 4
[ Period [ "2024-02-29" ] ] -> 4
[ Period [ "2024-03-01" ] ] -> 5
[ Period [ "2000-01-01" ] ] -> 6
[ Period [ "1900-03-01" ] ] -> 4
[ Period [ "2026-02-28" ] ] -> 6
[ Period [ "2026-03-01" ] ] -> 0
[ Period [ "1970-01-01" ] ] -> 4
[ Period [ "2099-12-31" ] ] -> 4
```