```
// writeRank: ранг концепта; пустой ранг (Rank :) — концепт больше не таксон, он убирается из Taxon всех дочерних
func (q *Medium) writeRank(frame string, pred []format.Value) error {
path := q.conceptFile(frame); q.known(path)
was := setting(path, "Rank") != ""
if err := q.writeParam(path, "Rank", pred); err != nil || !was || setting(path, "Rank") != "" {return err}
kids := q.invOf("Taxon", frame)
root, _ := q.linkRoot("Taxon")
for _, k := range kids {
	kp := q.conceptPath(k); if kp == "" {continue}
	d := disp.ReadLink(kp, "Taxon")
	var ns []format.Value
	for _, n := range d {if !format.SameTerm(n, frame) {ns = append(ns, format.Value{Kind: format.Term, Text: n})}}
	if err := q.writeLink(disp.ConceptName(kp, ""), "Taxon", ns, root, false); err != nil {return err}}; return nil }
```
[[ConceptFile]] [[ConceptName]] [[ConceptPath]] [[InvOf]] [[Kind]] [[Known]] [[LinkRoot]] [[Medium]] [[ReadLink]] [[SameTerm]] [[Setting]] [[Value]] [[WriteLink]] [[WriteParam]]
