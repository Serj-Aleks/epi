```
// restartWith: перезапуск — путь собранного сервера bin сторожу (файл EPI_NEXT, supervise) и выход с кодом 3: сторож запускает новый сервер; сторожа нет — этот работает дальше
func restartWith(bin string) {
next := os.Getenv("EPI_NEXT")
if next == "" {log.Printf("перезапуск: нет сторожа — перезапустите сервер"); return}
if err := os.WriteFile(next, []byte(bin), 0644); err != nil {log.Printf("перезапуск: %v", err); return}
log.Printf("перезапуск: новый код")
os.Exit(3) }
```