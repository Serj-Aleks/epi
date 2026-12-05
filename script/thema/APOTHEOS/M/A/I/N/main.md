```
// main: сервер панели — из папки script
func main() {
addr := flag.String("addr", "localhost:5832", "адрес")
flag.Parse()
dir, err := os.Getwd()
if err != nil {log.Fatal(err)}
if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {log.Fatal("запуск — из папки script: sh infra/epi.sh (или go run ./infra)")}
q, err := open(dir)
if err != nil {log.Fatal(err)}
http.HandleFunc("/api/", q.serve)
http.Handle("/", noCache(http.FileServer(http.FS(page))))
log.Printf("script: http://%s (данные: %s)", *addr, dir)
log.Fatal(http.ListenAndServe(*addr, nil)) }
```
[[Nocache]] [[Open]] [[Page]] [[Serve]]