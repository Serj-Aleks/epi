```
[ lecfl "thema/T/prtcl/seans-2026-11-01.epi" ] -> @none
[ "thema/T/prtcl/seans-2026-11-01.epi" notfl "[ 2 + 3 ] -> 5" ] -> @true
[ lecfl "thema/T/prtcl/seans-2026-11-01.epi" ] -> "[ 2 + 3 ] -> 5"
[ "thema/T/prtcl/seans-2026-11-21.epi" notfl "" . "thema/T/prtcl/seans-2026-11-16.epi" notfl "" . "thema/T/prtcl/ignor.epi" notfl "" ] -> @true
[ ctlog "thema/T/prtcl" ] -> [ "ignor.epi" "seans-2026-11-01.epi" "seans-2026-11-16.epi" "seans-2026-11-21.epi" ]
[ ctlog "thema/T" ] -> [ "prtcl/" ]
[ ctlog "thema/Z" ] -> @none
[ "thema/T/prtcl/ignor.epi" migrt "thema/T/ignor.epi" ] -> @true
[ ctlog "thema/T" ] -> [ "ignor.epi" "prtcl/" ]
[ "thema/T/ignor.epi" migrt "thema/T/prtcl/seans-2026-11-01.epi" ] -> mistk "уже есть"
[ "lexic/x.uic" notfl "x" ] -> mistk "только в темах"
[ lecfl "/etc/passwd" ] -> mistk "без «/» в начале"
[ lecfl "thema/../../x" ] -> mistk "«..» в пути"
[ "b" > "a" ] -> @true
[ "seans-2026-11-21.epi" > "seans-2026-11-16.epi" ] -> @true
[ Seans [ "T" ] ] -> [ [ "seans-2026-11-21.epi" @false ] [ "seans-2026-11-16.epi" @false ] [ "seans-2026-11-01.epi" @false ] ]
[ Seans [ "Z" ] ] -> []
[ clsfl "thema/T/prtcl/seans-2026-11-01.epi" ] -> @false
[ clsfl "thema/T/prtcl/seans-2026-11-02.epi" ] -> mistk "такого файла нет"
[ "thema/T/a" migrt "thema/T/b" ] -> mistk "такого файла или папки нет"
[ "thema/T/D/E/x.uic" notfl "" . "thema/T/D/E/x.uic" migrt "thema/T/x.uic" ] -> @true
[ likvd "thema/T/D" ] -> mistk "не пуста"
[ likvd "thema/T/D/E" . likvd "thema/T/D" ] -> @true
[ ctlog "thema/T" ] -> [ "ignor.epi" "prtcl/" "x.uic" ]
[ likvd "thema/T/x.uic" ] -> mistk "только пустую папку"
[ likvd "thema/T/Q" ] -> mistk "такой папки нет"
[ likvd "lexic" ] -> mistk "только в темах"
[ "thema/T/prtcl/ignor.epi" notfl "\"a b\"\nx : 5\n\n  \"c\"  \nX.\n" ] -> @true
[ Obscura [ "T" ] ] -> [ "a b" "x : 5" "c" "X." ]
[ Obscura [ "Z" ] ] -> []
[ Defin [ "thema/T/K/k.json" "Квадрат" "Ромб" ] ] -> @true
[ Defin [ "thema/T/K/k.json" "Квадрат" "Ромб" ] ] -> @false
[ Defin [ "thema/T/K/k.json" "Квадрат" "Ромб с Угол.Прямой" ] . lecfl "thema/T/K/k.json" ] -> "{\n  \"Квадрат\": [\n    \"Ромб\",\n    \"Ромб с Угол.Прямой\"\n  ]\n}"
[ "thema/T/K/j.json" notfl "{ не json" . Defin [ "thema/T/K/j.json" "Квадрат" "Ромб" ] ] -> mistk "json не читается"
[ Prcdnt [ [ [ "10" "Кошка" "на" "Коврик" ] [ "2" "A" "в" "B" ] [ "5" "M" "с" "N" ] ] ] ] -> [ [ "2" "A" "в" "B" ] [ "5" "M" "с" "N" ] [ "10" "Кошка" "на" "Коврик" ] ]
[ Prcdnt [ [] ] ] -> []
[ "thema/T/K/d.json" notfl "{\"ред\": \"Редукция\", \"модель системы\": [\"Описание\", 5, \"Схема\"], \"Corpus\": [\"x\"]}" ] -> @true
[ Lemma [ [ [ "thema/T/K/d.json" "Slovar" ] [ "thema/T/K/j.json" "Bad" ] ] ] ] -> [ [ "модель системы" "Описание" "Slovar" ] [ "модель системы" "Схема" "Slovar" ] [ "ред" "Редукция" "Slovar" ] ]
```