```
// wordEq: слова равны по первым d литерам, слово короче d — точно
function wordEq(a, b, d) { return a.length < d || b.length < d ? a === b : a.slice(0, d) === b.slice(0, d); }
```