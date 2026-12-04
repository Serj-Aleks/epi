```
// askName: строка ввода ждёт имя — темы, клона или нового концепта
function askName(m) {
mode = m; inp.disabled = false;
inp.value = m === "rename" ? last.theme : "";
inp.placeholder = m === "rename" ? "новое имя темы (Esc — отмена)" : m === "clone" ? "имя клона " + cloneSrc + " (Esc — отмена)" : m === "cnew" ? "имя нового концепта (Esc — отмена)" : "имя новой темы (Esc — отмена)";
inp.focus(); }
```
[[Clonesrc]] [[Inp]] [[Last]] [[Mode]]