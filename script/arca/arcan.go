// epi/script/arca/arcan.go
// arca: хранилище данных — темы, lexic, sdict, state.epi, pendens.uic; всё чтение, запись и обход данных — здесь (сервер infra и препозиции файлов scrin);
// ключ — путь; сейчас — файловая система, своё хранилище («ящики») подставляется сюда, не трогая остального кода
package arca
import ("io"; "io/fs"; "os"; "path/filepath"; "strings")
// Read: содержимое
func Read(path string) ([]byte, error) {return os.ReadFile(path) }
// Write: записать целиком — через временный файл, папки создаются
func Write(path string, b []byte) error {
if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {return err}
tmp := path + ".tmp"
if err := os.WriteFile(tmp, b, 0644); err != nil {return err}; return os.Rename(tmp, path) }
// WriteLines: строки целиком (Write)
func WriteLines(path string, lines []string) error {return Write(path, []byte(strings.Join(lines, "\n")+"\n")) }
// AppendFile: дописать текст; нет — появляется
func AppendFile(path, text string) error {
f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
if err != nil {return err}
if _, err := f.WriteString(text); err != nil {f.Close(); return err}; return f.Close() }
// Exists: есть
func Exists(path string) bool {_, err := os.Stat(path); return err == nil }
// Info: сведения — папка ли, закрыт ли для записи; нет — ошибка
func Info(path string) (fs.FileInfo, error) {return os.Stat(path) }
// CopyFile: копия src в dst, папки создаются (clone, import, union)
func CopyFile(src, dst string) error {
if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {return err}
in, err := os.Open(src)
if err != nil {return err}
defer in.Close()
out, err := os.Create(dst)
if err != nil {return err}
if _, err = io.Copy(out, in); err != nil {out.Close(); return err}; return out.Close() }
// Move: переместить from в to, папки to создаются
func Move(from, to string) error {
if err := os.MkdirAll(filepath.Dir(to), 0755); err != nil {return err}; return os.Rename(from, to) }
// Remove: убрать файл или пустую папку
func Remove(path string) error {return os.Remove(path) }
// RemoveAll: убрать со всем содержимым
func RemoveAll(path string) error {return os.RemoveAll(path) }
// MkDir: папка со всеми выше
func MkDir(path string) error {return os.MkdirAll(path, 0755) }
// Catalog: содержимое папки
func Catalog(dir string) ([]fs.DirEntry, error) {return os.ReadDir(dir) }
// Walk: обход папки со всем содержимым
func Walk(root string, fn fs.WalkDirFunc) error {return filepath.WalkDir(root, fn) }
// Lock: закрыть для записи (закрытый сеанс)
func Lock(path string) error {return os.Chmod(path, 0444) }
// ThemeIndex: указатель концептов темы в папке dir — имя (строчными) → файл
func ThemeIndex(dir string) map[string]string {
idx := map[string]string{}
Walk(dir, func(path string, d os.DirEntry, err error) error {
	if err != nil {return nil}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if !d.IsDir() && strings.HasSuffix(path, ".uic") {idx[strings.ToLower(strings.TrimSuffix(d.Name(), ".uic"))] = path}; return nil}); return idx }
