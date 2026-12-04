```
// slotOf: слот — определение, операнд или препозиция
func (in *Interp) slotOf(s *slot, right bool) nodus {
if s.def != nil {return in.defOf(s)}
if s.op == nil && s.prefix == nil {return in.operandOf(s.a, right)}
ptok := s.op
if s.prefix != nil {ptok = s.prefix}
n := &prepNode{s: s, key: format.Key(ptok.Text), fixed: ptok.Kind == format.Op, sym: ptok.Text}
if len(s.a) > 0 {n.a = in.operandOf(s.a, false)}
if s.op != nil && len(s.b) > 0 {n.b = in.operandOf(s.b, false)}; return n }
```
[[DefOf]] [[Interp]] [[Key]] [[Kind]] [[Nodus]] [[OperandOf]] [[PrepNode]] [[Slot]]
