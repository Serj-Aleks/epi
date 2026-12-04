```
// lensTabs: ↕ вкладки
async function lensTabs(box, c) {
const items = await tabsOf(c);
if (!items.length) { box.append(el("cempty", "нет дочерних")); return; }
tabsRender(box, items, cardSet(c, "Tabs")); }
```
[[Cardset]] [[El]] [[Tabsof]] [[Tabsrender]]