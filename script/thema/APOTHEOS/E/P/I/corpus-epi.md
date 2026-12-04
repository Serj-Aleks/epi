```
[ Scrib [ "thema/T/gradus.json" [] ] ] -> @false
[ lecfl "thema/T/gradus.json" ] -> @none
[ Scrib [ "thema/T/gradus.json" [ "A > B -> 1" "-1" ] ] ] -> @true
[ lecfl "thema/T/gradus.json" ] -> "{\n  \"Corpus\": [\n    \"A \\u003e B -\\u003e 1\",\n    \"-1\"\n  ]\n}"
[ "thema/T/signum.json" notfl ''{"Nomen": "Signum", "7": 2}'' ] -> @true
[ Scrib [ "thema/T/signum.json" [ "X > 0 -> 1" ] ] ] -> @true
[ lecfl "thema/T/signum.json" ] -> "{\n  \"7\": 2,\n  \"Corpus\": [\n    \"X \\u003e 0 -\\u003e 1\"\n  ],\n  \"Nomen\": \"Signum\"\n}"
[ Scrib [ "thema/T/signum.json" [] ] ] -> @true
[ lecfl "thema/T/signum.json" ] -> "{\n  \"7\": 2,\n  \"Nomen\": \"Signum\"\n}"
[ "thema/T/fractum.json" notfl "{ не json" ] -> @true
[ Scrib [ "thema/T/fractum.json" [ "1" ] ] ] -> mistk "thema/T/fractum.json: json не читается"
```