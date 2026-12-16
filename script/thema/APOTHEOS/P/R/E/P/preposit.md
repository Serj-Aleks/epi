Препозиция — терм со строчной буквы или символ. Интерпретатор для неё выбирает диспетчер, по порядку:
1. алиас автора (lexic/preposit) — на препозицию, на фрейм или цепочка;
2. интерпретаторы ядра (sdict, модели Prepos) — по очереди, отвечает первый, принявший операнды.
Не принял никто — предикация не распознана: вопрос «Записать её?», запись — prtcl/ignor.epi.

```
sdict/ интерпретаторы ядра: фрейм — модели, препозиции — Prepos
├── A/arifm.uic       Prepos : [ % * + - / // ]
├── A/assoc.uic       Prepos : [ annul injsn inuic jsnin lkeis parad uicin valut ]
├── C/chron.uic       Prepos : [ nun ]
├── C/clone.uic       Prepos : [ clone ]
├── E/epic.uic        Prepos : [ epic ]
├── E/erros.uic       Prepos : [ fixer mistk ]
├── E/exmpl.uic       Prepos : [ analg total vecsl ]
├── I/import.uic      Prepos : [ import ]
├── L/lnrfm.uic       Prepos : [ exp ln ]
├── L/logic.uic       Prepos : [ & < <= <> = > >= non | ]
├── M/metr.uic        Prepos : [ metr ]
├── N/nexus.uic       Prepos : [ nexus ]
├── Q/qwest.uic       Prepos : [ qwest ]
├── Q/qwizt.uic       Prepos : [ qwizt ]
├── R/radix.uic       Prepos : [ radix ]
├── R/rename.uic      Prepos : [ rename ]
├── R/rescr.uic       Prepos : [ rescr ]
├── S/scrin.uic       Prepos : [ clsfl ctlog lecfl likvd migrt notfl ]
├── S/serie.uic       Prepos : [ clear cnctn cnvrg combi divrg dstnz elmnt front index mutnt nitxt order post quant reduc txnin ]
├── T/trans.uic       Prepos : [ trans ]
├── T/trgnm.uic       Prepos : [ acos asin atan cos sin tan ]
├── U/union.uic       Prepos : [ union ]
├── V/versi.uic       Prepos : [ retr vers ]
└── Z/zycle.uic       Prepos : [ recur ]
---
lexic/preposit/ алиасы автора (на машине), файл — одна предикация
├── на препозицию     plus : +           — другое имя той же препозиции; алиас алиаса — maximus : max
├── на фрейм          max : Maximum      — фрейм с ролями In: «7 max 3» = Maximum [ 7 3 ]
└── цепочка           п : [ Цель … ]     — цели по порядку: фрейм с ролями In или препозиция
                                           prior : [ Positiv + ] — сначала Positiv, отказался — +
---
отказ фрейма в цепочке — ни один переход тела не сработал, «иначе» нет; @none — законный итог, не отказ
записи цепочки — «A п B», «п A»; «п { … }» — не распознано
препозиция определяется только алиасом или цепочкой; фрейм с телом — объект с прописной (In, Ex, Corpus)
```

---
[[Scheme]]
