```
// qinfo: подсказка строки списка — число параметров, спутники, ранг таксона
function qinfo(r) { return ["параметров " + (r.params || 0), r.sats ? "спутники " + r.sats : "", r.rank ? "Rank " + r.rank : ""].filter(Boolean).join(" · "); }
```