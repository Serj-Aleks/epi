```
// main: сервер панели — из папки script; адрес занят (перезапуск: прежний сервер ещё не вышел) — ждёт до 10 с
func main() {
addr := flag.String("addr", "localhost:5832", "адрес")
flag.Parse()
dir, err := os.Getwd()
if err != nil {log.Fatal(err)}
if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {log.Fatal("запуск — из папки script: go run ./infra")}
q, err := open(dir)
if err != nil {log.Fatal(err)}
http.HandleFunc("/api/", q.serve)
http.Handle("/", noCache(http.FileServer(http.FS(page))))
log.Printf("script: http://%s (данные: %s)", *addr, dir)
ln, err := net.Listen("tcp", *addr)
for i := 0; err != nil && i < 50; i++ {time.Sleep(200 * time.Millisecond); ln, err = net.Listen("tcp", *addr)}
if err != nil {log.Fatal(err)}
log.Fatal(http.Serve(ln, nil)) }
```
[[Nocache]] [[Open]] [[Page]] [[Serve]]