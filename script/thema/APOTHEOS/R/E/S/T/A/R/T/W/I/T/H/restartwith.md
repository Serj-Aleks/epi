```
// restartWith: перезапуск — собранный сервер bin запускается с теми же параметрами и выводом, этот выходит; новый ждёт, пока адрес освободится (main); не запустился — этот работает дальше
func restartWith(bin string) {
c := exec.Command(bin, os.Args[1:]...)
c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
if err := c.Start(); err != nil {log.Printf("перезапуск: %v", err); return}
log.Printf("перезапуск: новый код")
os.Exit(0) }
```