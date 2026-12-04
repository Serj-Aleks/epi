```
// wordsOf: слова строки в нижнем регистре
function wordsOf(s) { return s.toLowerCase().split(/[\s\-_]+/).filter(Boolean); }
```