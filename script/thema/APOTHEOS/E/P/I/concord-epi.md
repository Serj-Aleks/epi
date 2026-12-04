```
[ Verb [ "Cards-js" ] ] -> [ "cards" "js" ]
[ Verb [ "I-sort  Rank" ] ] -> [ "i" "sort" "rank" ]
[ Verb [ "Gloria" ] ] -> [ "gloria" ]
[ Verb [ "Num_ber x" ] ] -> [ "num" "ber" "x" ]
[ Verb [ "-a-" ] ] -> [ "a" ]
[ Verb [ "Ум" ] ] -> [ "ум" ]
[ Verb [ "" ] ] -> []
[ Concord [ [ [ "glotta" ] ] [ [ "glossa" ] [ "lexika" ] ] 3 ] ] -> @true
[ Concord [ [ [ "glotta" ] ] [ [ "glossa" ] [ "lexika" ] ] 4 ] ] -> @false
[ Concord [ [ [ "ум" ] ] [ [ "ум" "x" ] ] 3 ] ] -> @true
[ Concord [ [ [ "dict" ] [ "lexika" ] ] [ [ "dictionary" ] ] 4 ] ] -> @true
[ Concord [ [ [ "nun" ] ] [ [ "num" ] ] 3 ] ] -> @false
[ Concord [ [ [ "cards" "js" ] ] [ [ "nexus" "js" ] ] 3 ] ] -> @true
[ P.A : ( Verb [ "Cards-js" ] ) . P.B : ( Verb [ "Nexus-js" ] ) . P.C : ( Verb [ "Glotta" ] ) . P.D : ( Verb [ "Glossa Lexika" ] ) ] -> @none
[ Concord [ [ P.A ] [ P.B ] 3 ] ] -> @true
[ Concord [ [ P.C ] [ P.D ] 3 ] ] -> @true
[ Concord [ [ P.C ] [ P.D ] 4 ] ] -> @false
[ Concord [ [ P.C ] [ P.A P.B ] 2 ] ] -> @false
```