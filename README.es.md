# ARA 1380 — Curador de Genealogía Cultural

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Marcos de oro viejo para las historias que guardan las familias.

**Selecciona y contextualiza acervos de genealogía cultural.** (Go, oro viejo / vitrina de retratos.)

![print](assets/print.png)

## Qué hace

Local/private agent: analyzes the JSON you provide, scores each entry, ranks the
results and surfaces explicit warnings (missing consent/provenance/sources/metadata,
depending on the domain). Trilingual interface EN (default) / PT / ES with a visible
selector and saved preference.

## Resultado real de la demo

Fixed offline demo (`./bin/ara1380 demo`, reference date 2026-12-17) — average score **67**:

| Elemento | Puntuación |
|---|---|
| Retrato de casamento, 1924 | 86 |
| Carta de travessia | 76 |
| Foto sem legenda | 40 |

![chart](assets/grafico.svg)

## Cómo ejecutar

```sh
./bin/ara1380 demo
./bin/ara1380 curate exemplo/acervo.json
./bin/ara1380 grafico assets/grafico.svg
./bin/ara1380 serve   # http://127.0.0.1:13800
make check
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1380","porta":13800}`
- `GET /api/demo`
- `POST /api/curate` with the JSON shown in `exemplo/acervo.json`

## Pruebas

`make check` runs the test suite (including trilingual EN/PT/ES coverage: same i18n
keys, selector, saved preference, three linked READMEs), regenerates the chart and
diffs it byte-for-byte, and runs the demo and the main command on the example.

## Privacidad

Runs only on `127.0.0.1:13800`. No external network, no CDN, no telemetry,
standard library only, zero dependencies. Your data never leaves your machine.

## Límites honestos

Scores are transparent heuristics over the fields you provide — they do not verify
facts, authenticity, consent or rights in the real world, and do not replace
community consultation, professional archivists/curators, or official records.
Fictional demo data only.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
