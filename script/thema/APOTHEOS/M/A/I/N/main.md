```
// main: сервер панели — из папки script; запущен из терминала (нет EPI_SERVER) — сторож (supervise), сервер — его дочерний процесс; адрес занят (прежний сервер ещё не вышел) — ждёт до 10 с
func main() {
addr := flag.String("addr", "localhost:5832", "адрес")
flag.Parse()
if os.Getenv("EPI_SERVER") != "1" {os.Exit(supervise())}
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
[[NoCache]] [[Open]] [[Page]] [[Serve]] [[Supervise]]
