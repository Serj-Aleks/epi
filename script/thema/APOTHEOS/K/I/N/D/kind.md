```
// Kind: класс значения
type Kind int
const (
	Array      Kind = iota // [ ]
	Object                 // { }
	Expr                   // ( )
	Integer                // 123
	Decimal                // 1.23
	Money                  // $1.23
	Tuple                  // 1.2.3
	Range                  // 1..20
	Coord                  // 12x340
	Hex                    // #1A2B
	Date                   // 2021-4-5, 2021-4-5/10:23:45, 2021-4-5/10:23:45+2:00
	Time                   // 10:23:45
	String                 // "abc"
	LongString             // ''abc''
	Tag                    // <abc>
	File                   // %abc
	URL                    // abc://
	Email                  // ab@cde
	Binary16               // #"a1b2"
	Binary64               // ##"atbf"
	Term                   // abc
	GetTerm                // :abc
	LitTerm                // 'abc
	Selector               // .abc
	Refinement             // /abc
	Literal                // @abc
	Field                  // abc.def
	GetField               // :abc.def
	Path                   // abc/def
	Op) // + - * / < > ... ->
```