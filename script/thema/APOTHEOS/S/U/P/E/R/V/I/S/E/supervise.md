```
// supervise: сторож в терминале — сервер (тот же исполняемый, EPI_SERVER=1) дочерним процессом с тем же выводом; сервер вышел с кодом 3 (epic записал новый код и собрал сервер, путь — в файле EPI_NEXT) — запускается новый,
// иначе сторож выходит с кодом сервера; Ctrl+C останавливает обоих — сторож остаётся на переднем плане терминала
func supervise() int {
bin, err := os.Executable()
if err != nil {log.Print(err); return 1}
nf, err := os.CreateTemp("", "epi-next-")
if err != nil {log.Print(err); return 1}
next := nf.Name()
nf.Close()
defer os.Remove(next)
for {
	c := exec.Command(bin, os.Args[1:]...)
	c.Env = append(os.Environ(), "EPI_SERVER=1", "EPI_NEXT="+next)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := c.Run()
	if c.ProcessState == nil {log.Print(err); return 1}
	if code := c.ProcessState.ExitCode(); code != 3 {return code}
	b, err := os.ReadFile(next)
	if err != nil || len(b) == 0 {log.Printf("перезапуск: нет пути нового сервера"); return 1}
	bin = string(b)}}
```