```
// cardSet: значение параметра концепта без скобок и кавычек (Tabs : "hrznt" — как Tabs : hrznt)
function cardSet(c, k) { for (const l of c.lines || []) { if (l.startsWith(k + " : ")) return l.slice(k.length + 3).replace(/^\[\s*|\s*\]$/g, "").trim().replace(/^"(.*)"$/, "$1"); } return ""; }
```