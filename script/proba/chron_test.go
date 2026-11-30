// epi/script/proba/chron_test.go
// тесты времени (disp/chron.go): nun при подменённых часах и имя нового сеанса — системный фрейм Novus (newSeans, prtcl.go)
package proba
import ("testing"; "time"; "epi/script/disp")
// TestNunc: nun 0 и nun -1 при часах 26.11.2026 17:31:05 Берлин; системный фрейм Novus (sdict) — «seans-» + дата + «.uic», как прежний time.Now().Format("2006-01-02") в newSeans
func TestNunc(t *testing.T) {
zone, _ := time.LoadLocation("Europe/Berlin")
at := time.Date(2026, 11, 26, 17, 31, 5, 0, zone)
disp.Nun = func() time.Time {return at}
defer func() {disp.Nun = time.Now}()
for src, want := range map[string]string{
	"nun 0": "2026-11-26/17:31:05+1:00",
	"nun -1": "2026-11-25/17:31:05+1:00",
	"Novus [ 0 ]": `"seans-` + at.Format("2006-01-02") + `.uic"`,
	"Novus [ 36 ]": `"seans-` + at.AddDate(0, 0, 36).Format("2006-01-02") + `.uic"`} {
	in, env := disp.New(1000, nil), disp.NewEnv(nil)
	sdictLoad(t, in, env)
	v, err := in.Run(src, env)
	if got := v.String(); err != nil || got != want {t.Errorf("%q: %q %v, ждём %q", src, got, err, want)}} }
