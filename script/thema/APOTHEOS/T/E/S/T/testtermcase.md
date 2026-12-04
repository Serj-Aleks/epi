```
// Регистр значим по первой букве: строчная — препозиция,
// прописная — объект; остальные буквы — без учёта регистра
func TestTermCase(t *testing.T) {
if !SameTerm("First-Name", "First-NAME") || SameTerm("First", "first") || SameTerm("a", "b") {t.Fatal("сравнение термов")}
if !SameTerm("Нумерация", "НУМЕРАЦИЯ") || SameTerm("Нумерация", "нумерация") {t.Fatal("сравнение термов кириллицей")}
if !IsPrepTerm("plus") || IsPrepTerm("Plus") || !IsPrepTerm("в") || IsPrepTerm("Тема") {t.Fatal("препозиция — со строчной буквы")} }
```
[[Isprepterm]] [[Sameterm]]