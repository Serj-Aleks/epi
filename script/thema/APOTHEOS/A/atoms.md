```
// atoms: классы атомов и их шаблоны
var atoms = []struct {
	kind Kind
	re   *regexp.Regexp}{
	{Money, regexp.MustCompile(`^-?\$[0-9]+(\.[0-9]+)?$`)},
	{Hex, regexp.MustCompile(`^#[0-9A-Fa-f]+$`)},
	{Date, regexp.MustCompile(`^[0-9]{1,4}-[0-9]{1,2}-[0-9]{1,2}(/[0-9]{1,2}:[0-9]{2}(:[0-9]{2}(\.[0-9]+)?)?([+-][0-9]{1,2}:[0-9]{2})?)?$`)},
	{Time, regexp.MustCompile(`^-?[0-9]+:[0-9]{2}(:[0-9]{2}(\.[0-9]+)?)?$`)},
	{Range, regexp.MustCompile(`^-?[0-9]+\.\.-?[0-9]+$`)},
	{Coord, regexp.MustCompile(`^-?[0-9]+x-?[0-9]+$`)},
	{Tuple, regexp.MustCompile(`^[0-9]+(\.[0-9]+){2,}$`)},
	{Decimal, regexp.MustCompile(`^-?[0-9]+\.[0-9]+([eE][+-]?[0-9]+)?$`)},
	{Integer, regexp.MustCompile(`^-?[0-9]+$`)},
	{URL, regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*://[^\s]*$`)},
	{Email, regexp.MustCompile(`^[^@\s"<>]+@[^@\s"<>]+$`)},
	{File, regexp.MustCompile(`^%[^\s]+$`)},
	{Literal, regexp.MustCompile(`^@` + termRe + `$`)},
	{LitTerm, regexp.MustCompile(`^'` + termRe + `$`)},
	{Selector, regexp.MustCompile(`^\.` + termRe + `$`)},
	{Refinement, regexp.MustCompile(`^/` + termRe + `$`)},
	{GetField, regexp.MustCompile(`^:` + termRe + `(\.` + termRe + `)+$`)},
	{Field, regexp.MustCompile(`^` + termRe + `(\.` + termRe + `)+$`)},
	{Path, regexp.MustCompile(`^` + termRe + `(/` + termRe + `)+$`)},
	{GetTerm, regexp.MustCompile(`^:` + termRe + `$`)},
	{Term, regexp.MustCompile(`^` + termRe + `$`)},}
```
[[Kind]] [[Termre]]