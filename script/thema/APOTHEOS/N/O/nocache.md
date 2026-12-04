```
// noCache: страница панели всегда свежая — браузер не берёт прежние стили и код из кэша после обновления
func noCache(h http.Handler) http.Handler {return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {w.Header().Set("Cache-Control", "no-cache"); h.ServeHTTP(w, r)}) }
```