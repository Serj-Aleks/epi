```
[ Gindx { N : 0 } ] -> "OOO"
[ Gindx { N : 1 } ] -> "OOI"
[ Gindx { N : 17 } ] -> "OOG"
[ Gindx { N : 18 } ] -> "OIO"
[ Gindx { N : 25 } ] -> "OIL"
[ Gindx { N : 5831 } ] -> "GGG"
[ Gindx { N : 5832 W : 4 } ] -> "IOOO"
[ Gindx { N : 25 W : 5 } ] -> "OOOIL"
[ Gindx { G : "OOO" } ] -> 0
[ Gindx { G : "OIL" } ] -> 25
[ Gindx { G : "GGG" } ] -> 5831
[ Gindx { G : "IOOO" } ] -> 5832
[ Gindx { G : "OOOIL" } ] -> 25
[ Gindx { G : ( Gindx { N : 1234 } ) } ] -> 1234
[ Gindx { G : ( Gindx { N : 123456 W : 5 } ) } ] -> 123456
[ Gindx { N : 5832 } ] -> mistk "Gindx: номер не помещается в индекс (знаков — W, без W — три)"
[ Gindx { N : -1 } ] -> mistk "Gindx: номер — не меньше 0, знаков — не меньше 1"
[ Gindx { G : "" } ] -> mistk "Gindx: индекс — знаки из OIZTYVSLANXEDBHFMG"
[ Gindx { G : "OIW" } ] -> mistk "Gindx: индекс — знаки из OIZTYVSLANXEDBHFMG"
[ Gindx { G : "OWI" } ] -> mistk "Gindx: индекс — знаки из OIZTYVSLANXEDBHFMG"
```