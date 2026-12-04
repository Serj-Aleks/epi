```
[ Simplex.In : [ X ] . Simplex.Conseq : [ Y ] ] -> @none
[ Simplex : [ ( Simplex.X + 0 ) -> Simplex.X . ( Simplex.X * 1 ) -> Simplex.X . ( Simplex.X - Simplex.X ) -> 0 . ( caput Simplex.X Simplex.Y ) -> Simplex.X . ( final Simplex.X Simplex.Y ) -> [ Simplex.Y ] ] ] -> @none
[ rescr Simplex [ A.B + 0 ] ] -> [ A.B ]
[ rescr Simplex [ ( 2 + 3 ) * 1 ] ] -> [ ( 2 + 3 ) ]
[ rescr Simplex [ A.B - A.B ] ] -> [ 0 ]
[ rescr Simplex [ caput 1 2 3 ] ] -> [ 1 ]
[ rescr Simplex [ final 1 2 3 ] ] -> [ [ 2 3 ] ]
[ rescr Simplex [ final 1 ] ] -> [ [] ]
[ rescr Simplex [ A.B - A.C ] ] -> notintrprt "ни одно правило"
[ Simplex.Idem : @true ] -> @none
[ rescr Simplex [ A.B - A.C ] ] -> [ A.B - A.C ]
[ Simplex.Idem : @false ] -> @none
[ rescr Simplex [ ( A.B + 0 ) * 1 ] ] -> [ ( A.B + 0 ) ]
[ Simplex.Iterum : @true ] -> @none
[ rescr Simplex [ ( A.B + 0 ) * 1 ] ] -> [ A.B ]
[ rescr Simplex [ ( ( A.B * 1 ) + 0 ) * 1 ] ] -> [ A.B ]
[ X.B : 5 . Simplex.Agit : @true ] -> @none
[ rescr Simplex [ ( X.B + 0 ) * 1 ] ] -> 5
[ rescr Simplex [ final 1 2 3 ] ] -> [ 2 3 ]
[ rescr Simplex [ ( X.B * 2 ) - ( X.B * 2 ) ] ] -> 0
```