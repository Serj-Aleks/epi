```
// epi/script/disp/erros.go
// erros: интерпретатор ошибок — mistk T: поднять ошибку с текстом T (вычисление прекращается вверх по вызовам, как return err в Go);
// fixer [ предикация ]: выполнить с перехватом — пара [ значение @none ] или [ @none "текст ошибки" ]; нераспознанное внутри — тоже ошибка, без вопроса
package disp
import ("errors"; "epi/script/format")
```
{{Errosframe}}
{{Raise}}
{{KMistk}}
{{Fixer}}
{{KFixer}}