```
// nxSvg: граф — nw, wt, sw слева, ne, et, se справа, nr сверху, st снизу; тёмный треугольник — в подсказке есть соседи
function nxSvg(box, data) {
const g = NXG, center = data.center.name;
const [nw, sw, wt, ne, se, et, nr, st] = ["nw", "sw", "wt", "ne", "se", "et", "nr", "st"].map(s => data[s] || []);
const ln = nxNeeds(nw.length, wt.length, sw.length), rn = nxNeeds(ne.length, et.length, se.length);
const nrH = nxColH(nr.length), stH = nxColH(st.length);
const topH = nr.length ? nrH + g.vSpacing * 2 : 0, botH = st.length ? stH + g.vSpacing * 2 : 0;
const above = Math.max(ln.above, rn.above, topH + g.nodeH / 2), below = Math.max(ln.below, rn.below, botH + g.nodeH / 2);
const yAxis = above + g.padding, H = above + below + g.padding * 2;
const hasL = !!(nw.length || sw.length || wt.length), hasR = !!(ne.length || se.length || et.length), hasIn = hasL || nr.length > 0;
let x = g.padding;
const xL = hasL ? x : null; if (hasL) x += g.nodeW + g.hSpacing;
const xLC = hasL ? x : null, xM = (xLC || g.padding) + (nr.length ? g.collectorGap : 0);
x = Math.max(x, xM) + g.hSpacing;
const xC = x; x += g.nodeW + g.hSpacing;
const xBC = x; if (hasR) x += g.collectorGap;
const xRC = hasR ? x : null; if (hasR) x += g.hSpacing;
const xR = hasR ? x : null; if (hasR) x += g.nodeW;
const W = (st.length && !hasR ? xBC : x) + g.padding;
const svg = document.createElementNS(SVGNS, "svg"); svg.setAttribute("width", W); svg.setAttribute("height", H); svg.setAttribute("class", "dag-svg");
svg.innerHTML = '<defs><marker id="dag-arrow" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="5" markerHeight="5" orient="auto-start-reverse"><path d="M 0 0 L 10 5 L 0 10 z" fill="#a8a49e"/></marker></defs>';
box.append(svg);
const poly = (pts, arrow, cv) => { const e = document.createElementNS(SVGNS, "polyline"); e.setAttribute("points", pts.map(p => p.x + "," + p.y).join(" "));
  e.setAttribute("stroke", cv ? `var(${cv})` : "#c9bfa8"); e.setAttribute("stroke-width", "1.5"); e.setAttribute("fill", "none"); if (arrow) e.setAttribute("marker-end", "url(#dag-arrow)"); svg.append(e); };
const node = (n, x, y, isC, cv) => {
  const grp = document.createElementNS(SVGNS, "g"); grp.setAttribute("transform", `translate(${x},${y})`); grp.setAttribute("class", isC ? "dag-node dag-node-center" : "dag-node");
  const rect = document.createElementNS(SVGNS, "rect"); rect.setAttribute("width", g.nodeW); rect.setAttribute("height", g.nodeH); rect.setAttribute("rx", 3); rect.setAttribute("class", "dag-node-rect");
  if (n.color) { rect.style.stroke = n.color; rect.style.fill = "transparent"; } else if (cv) { rect.style.stroke = `var(${cv})`; rect.style.fill = `var(${cv}-bg, transparent)`; }
  grp.append(rect);
  const fo = document.createElementNS(SVGNS, "foreignObject"), sz = g.nodeH - 6; fo.setAttribute("x", 2); fo.setAttribute("y", 2); fo.setAttribute("width", sz); fo.setAttribute("height", sz); fo.style.pointerEvents = "none";
  const div = document.createElement("div"); div.style.cssText = "width:100%;height:100%;display:flex;align-items:center;justify-content:flex-start;"; nxIcon(div, n.icon); fo.append(div); grp.append(fo);
  const tx = g.nodeW - 10, ty = g.nodeH / 2, tg = document.createElementNS(SVGNS, "g"); tg.setAttribute("class", "dag-trigger");
  const hit = document.createElementNS(SVGNS, "rect"); hit.setAttribute("x", g.nodeW - 18); hit.setAttribute("width", 18); hit.setAttribute("height", g.nodeH); hit.setAttribute("fill", "transparent");
  const arr = document.createElementNS(SVGNS, "path"); arr.setAttribute("d", `M ${tx - 4} ${ty - 4} L ${tx + 2} ${ty} L ${tx - 4} ${ty + 4} z`);
  arr.setAttribute("class", isC || nxVisible(n, center).length ? "dag-trigger-arrow active" : "dag-trigger-arrow");
  tg.append(hit, arr); tg.addEventListener("click", e => nxTip(e, n, center));
  if (!isC) grp.addEventListener("click", e => { if (!e.target.closest(".dag-trigger")) nodeGo(n); });
  grp.append(tg); svg.append(grp); };
const incoming = (list, xN, y0, xCol, mX, cv) => { if (!list.length) return;
  const it = nxGroup(list, y0), dX = xCol < xN ? xN : xN + g.nodeW;
  it.forEach(({ n, y }) => { node(n, xN, y, false, cv); poly([{ x: dX, y: y + g.nodeH / 2 }, { x: xCol, y: y + g.nodeH / 2 }], false, cv); });
  const y1 = it[0].y + g.nodeH / 2, y2 = it[it.length - 1].y + g.nodeH / 2;
  if (y2 > y1) poly([{ x: xCol, y: y1 }, { x: xCol, y: y2 }], false, cv);
  const ne = Math.abs(y1 - yAxis) < Math.abs(y2 - yAxis) ? y1 : y2;
  poly([{ x: xCol, y: ne }, { x: xCol, y: yAxis }, { x: mX, y: yAxis }], false, cv); };
const outgoing = (list, xN, y0, xCol, cX, cv) => { if (!list.length) return;
  const it = nxGroup(list, y0), y1 = it[0].y + g.nodeH / 2, y2 = it[it.length - 1].y + g.nodeH / 2;
  const ne = Math.abs(y1 - yAxis) < Math.abs(y2 - yAxis) ? y1 : y2;
  poly([{ x: cX, y: yAxis }, { x: xCol, y: yAxis }, { x: xCol, y: ne }], false, cv);
  if (y2 > y1) poly([{ x: xCol, y: y1 }, { x: xCol, y: y2 }], false, cv);
  const aX = xCol < xN ? xN : xN + g.nodeW;
  it.forEach(({ n, y }) => { poly([{ x: xCol, y: y + g.nodeH / 2 }, { x: aX, y: y + g.nodeH / 2 }], true, cv); node(n, xN, y, false, cv); }); };
const yCT = yAxis - g.nodeH / 2;
if (hasL) { const L = nxColumn(nw, wt, sw, yAxis);
  incoming(nw, xL, L.upperY, xLC, xM, "--graph-nw"); incoming(wt, xL, L.middleY, xLC, xM, "--graph-wt"); incoming(sw, xL, L.lowerY, xLC, xM, "--graph-sw"); }
if (nr.length) incoming(nr, xC, yCT - (nrH + g.vSpacing * 2), xM, xM, "--graph-nr");
if (hasIn) poly([{ x: xM, y: yAxis }, { x: xC, y: yAxis }], true);
node(data.center, xC, yCT, true);
if (hasR) { const R = nxColumn(ne, et, se, yAxis);
  outgoing(ne, xR, R.upperY, xRC, xC + g.nodeW, "--graph-nw"); outgoing(et, xR, R.middleY, xRC, xC + g.nodeW, "--graph-wt"); outgoing(se, xR, R.lowerY, xRC, xC + g.nodeW, "--graph-sw"); }
if (st.length) outgoing(st, xC, yCT + g.nodeH + g.vSpacing * 2, xBC, xC + g.nodeW, "--graph-nr"); }
```
[[Nodego]] [[Nxcolh]] [[Nxcolumn]] [[Nxg]] [[Nxgroup]] [[Nxicon]] [[Nxneeds]] [[Nxtip]] [[Nxvisible]] [[Svgns]]