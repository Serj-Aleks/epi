```
// motor: записи по очереди; после каждой — отложенные вопросы (askAt), в том числе при ошибке; паника — в pan (loop решает, кто её примет)
func (in *Interp) motor(base int, acc *format.Value) (err error, pan any) {
defer func() {if r := recover(); r != nil {pan = r}}()
if in.pendAt() {if err = in.askAt(acc); err != nil {return err, nil}}
for len(in.ks) > base {
	switch in.ks[len(in.ks)-1].op {
	case opBlock: err = in.kBlock(acc)
	case opPrep: err = in.kPrep(acc)
	case opVia: err = in.kViam(acc)
	case opDef: err = in.kDef(acc)
	case opCall: err = in.kCall(acc)
	case opRecur: err = in.kRecur(acc)
	case opReduc: err = in.kReduc(acc)
	case opOrder: err = in.kOrder(acc)
	case opVecsl: err = in.kVecsl(acc)
	case opMistk: err = in.kMistk(acc)
	case opFixer: err = in.kFixer(acc)}
	if in.pendAt() {if e := in.askAt(acc); err == nil {err = e}}
	if err != nil {return err, nil}}
return nil, nil }
```
[[AskAt]] [[Interp]] [[KBlock]] [[KCall]] [[KDef]] [[KFixer]] [[KMistk]] [[KOrder]] [[KPrep]] [[KRecur]] [[KReduc]] [[KVecsl]] [[KViam]] [[OpBlock]] [[PendAt]] [[Value]]