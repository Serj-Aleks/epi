```
// ConceptName: имя концепта из имени файла с прописной первой буквой (К/В/А/Д/Р/А/Т/квадрат.uic → Квадрат)
func ConceptName(path, root string) string { return format.Capital(strings.TrimSuffix(filepath.Base(path), ".uic")) }
```
[[Capital]]