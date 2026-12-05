```
// reJsDecl: объявление js — function, let, const, var и имя
var reJsDecl = regexp.MustCompile(`^\s*(?:async\s+)?(?:function\s*\*?|let|const|var)\s+([A-Za-z_$][\w$]*)`)
```