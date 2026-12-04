```
[ "2026-11-26" analg ''[0-9]{4}-[0-9]{2}-[0-9]{2}'' ] -> @true
[ "дата 2026-11-26" analg ''[0-9]{4}-[0-9]{2}-[0-9]{2}'' ] -> @false
[ "Gradus" analg ''\pL[\pL\pN_-]*'' ] -> @true
[ "Entries[[ [[JsonAny" analg ''\pL[\pL\pN_-]*'' ] -> @false
[ "см. [[Entries]] и [[JsonAny]]" total ''\[\[([^\]]+)\]\]'' ] -> [ [ "[[Entries]]" "Entries" ] [ "[[JsonAny]]" "JsonAny" ] ]
[ "ссылок нет" total ''\[\[([^\]]+)\]\]'' ] -> []
[ "a1b22c333" total ''[0-9]+'' ] -> [ [ "1" ] [ "22" ] [ "333" ] ]
[ "<b>жирный</b> текст" vecsl [ ''<[^>]*>'' "" ] ] -> "жирный текст"
[ "2026-11-26" vecsl [ ''([0-9]+)-([0-9]+)-([0-9]+)'' "$3.$2.$1" ] ] -> "26.11.2026"
[ Ampla.In : [ M N ] . Ampla : [ "[[" cnctn ( ( divrg Ampla.N ) cnctn "]]" ) ] ] -> @none
[ "см. [[Nun]] и [[num]]" vecsl [ ''\[\[([^\]]+)\]\]'' Ampla ] ] -> "см. [[NUN]] и [[NUM]]"
[ "abc" vecsl [ ''['' "" ] ] -> notintrprt "шаблон не читается"
[ "abc" vecsl [ ''b'' Nemo ] ] -> notintrprt "нужен фрейм с ролями In"
[ Nullum.In : [ M ] . Nullum : [ 5 ] ] -> @none
[ "abc" vecsl [ ''b'' Nullum ] ] -> mistk "вернул не строку"
[ "abc" analg ''['' ] -> notintrprt "не интерпретирует"
[ Nomin [ "Вызывает [[Entries]] и [[JsonAny]] (рекурсия), снова [[entries]].\n```\nx := m[[0]]\n```\n[[ Clavis ]] [[]] [[Flag]]\n" ] ] -> [ "Clavis" "Entries" "Flag" "JsonAny" ]
[ Nomin [ "Ссылок нет\n" ] ] -> []
[ Nomin [ "[[Zeta]] [[alpha]] [[Beta]]\n" ] ] -> [ "Beta" "Zeta" "alpha" ]
[ Nomin [ "см. [[Entries[[ [[JsonAny]] и [[Flag]]" ] ] -> mistk "ссылка «[[Entries[[ [[JsonAny]]» — не имя концепта"
[ Nomin [ "[[A.B]]" ] ] -> mistk "ссылка «[[A.B]]» — не имя концепта"
[ fixer [ Nomin [ "[[Beta]] [[ ]]" ] ] ] -> [ [ "Beta" ] @none ]
[ Nomin [ "[[A]]\n```\nx := \"``` [[0]] ```\"\n```\n[[B]]" ] ] -> [ "A" "B" ]
[ Versus [ "2 + 3" "5" @false ] ] -> "[ 2 + 3 ] -> 5\n"
[ Versus [ "clone [ A B ]" "концепт B уже есть" @true ] ] -> "[ clone [ A B ] ] -> mistk \"концепт B уже есть\"\n"
[ Versus [ "X." "a b" @false ] ] -> "\"X.\" -> \"a b\"\n"
[ Lexis [ "Квадрат — это ромб с прямыми углами." ] ] -> [ "квадрат" "—" "это" "ромб" "с" "прямыми" "углами" "." ]
[ Lexis [ "H2O - вода; кто-то -нечто- a--b –x" ] ] -> [ "h2o" "—" "вода" "." "кто-то" "—" "нечто" "a--b" "—" "x" ]
[ Lexis [ "" ] ] -> []
[ Frasis [ "Угол — прямой. Квадрат — ромб!  ;" ] ] -> [ "Угол — прямой" "Квадрат — ромб" ]
[ Includ [ [ "{{Num}} и {{ Nun }}\n```\n{{Kod}}\n```\n{{num}} {{}} {{ }}" "{{Nul}}" ] ] ] -> [ "Num" "Nun" "Nul" ]
[ Typog [ "# Заг *x*\nтекст [[ Num ]] и **ж** {{Nun}}" "Тест" ] ] -> "<h1>Заг <em>x</em></h1><p>текст <a href=\"#\" class=\"cref\" data-n=\"Num\">Num</a> и <strong>ж</strong> {{Nun}}</p>"
[ Typog [ "2. c\n3. d\n\n| A | `b|c` |\n|---|---|\n| 1 | 2 |" "Тест" ] ] -> "<ol start=\"2\"><li>c</li><li>d</li></ol><table><tr><th>A</th><th><code>b|c</code></th></tr><tr><td>1</td><td>2</td></tr></table>"
[ Typog [ "```go\nx < 1 && {a}\n```\n![al](p.png)" "Тест" ] ] -> "<p><pre><code>x &lt; 1 &amp;&amp; &#123;a}</code></pre></p><p><img src=\"/api/img?name=Тест&f=p.png\" alt=\"al\" style=\"max-width:100%\"></p>"
```