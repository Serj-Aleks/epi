```
// api: запрос к серверу, с body — POST
async function api(path, body) {
const r = await fetch(path, body === undefined ? {} : { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
if (!r.ok) throw new Error(await r.text());
return r.json(); }
```