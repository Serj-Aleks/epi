```
func expect(t *testing.T, cases map[string]string) {
t.Helper()
for src, want := range cases {
	got, _, _, err := runText(t, src, 100)
	if err != nil || got != want {t.Errorf("%q: %q %v, ожидалось %q", src, got, err, want)}} }
```
[[Runtext]]