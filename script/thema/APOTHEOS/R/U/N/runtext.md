```
// runText: интерпретировать текст; ответы на вопросы системы — по очереди из answers
func runText(t *testing.T, text string, limit int, answers ...bool) (string, *disp.Interp, []string, error) {
t.Helper()
var asked []string
in := disp.New(limit, func(q string) bool {
	asked = append(asked, q)
	if len(answers) == 0 {t.Fatalf("неожиданный вопрос: %s", q)}
	a := answers[0]
	answers = answers[1:]; return a})
v, err := in.Run(text, disp.NewEnv(nil)); return v.String(), in, asked, err }
```
[[Interp]] [[NewEnv]] [[New]] [[Run]] [[Value-string]]