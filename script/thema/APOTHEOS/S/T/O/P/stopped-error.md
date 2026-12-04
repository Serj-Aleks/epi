```
// Error: текст остановки по лимиту
func (s Stopped) Error() string {return fmt.Sprintf("остановлено пользователем после %d шагов", s.Steps) }
```
[[Stopped]]