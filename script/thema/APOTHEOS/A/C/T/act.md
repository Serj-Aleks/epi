```
// act: действие на сервере и новое состояние
async function act(path, body) { try { show(await api(path, body)); } catch (e) { note.textContent = e.message; } }
```
[[Api]] [[Note]] [[Show]]