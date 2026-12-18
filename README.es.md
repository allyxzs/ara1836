<p align="center"><img src="assets/demo.gif" alt="ARA 1836 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1836 logo" width="120"></p>

# ARA 1836 — Solo Travel Safety Notebook

**Balizas de registro, contactos de confianza y copias de documentos — un cuaderno de seguridad tranquilo para viajar solo.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1836/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1836 convierte tu plan de viaje en solitario en una puntuación de preparación: registros hechos o atrasados, tiempo desde tu última señal, cobertura de contactos de confianza y copias de documentos. Señala la siguiente acción más importante.

- Interfaz oscura premium única, con metáfora, paleta y diseño propios
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo sin conexión determinista, gráfico SVG del propio código
- Cero dependencias — solo biblioteca estándar

## Interfaz

![ARA 1836](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1836 demo
./bin/ara1836 check exemplo/checkins.json
./bin/ara1836 grafico assets/grafico.svg
./bin/ara1836 serve   # http://127.0.0.1:18360
make check
```

## Demo determinista

```text
ARA 1836 — Solo Travel Safety Notebook (demo, 2026-12-18)
- 2026-12-15T20:00 · Arrival hostel · done · notify Marta
- 2026-12-16T18:00 · Old town walk · done · notify Marta
- 2026-12-17T08:00 · Night train · done · notify Leo
- 2026-12-18T09:00 · Mountain village · done · notify Marta
- 2026-12-18T12:00 · Lake ferry · OVERDUE · notify Leo
- 2026-12-19T20:00 · Next city arrival · planned · notify Marta
score 73 (steady) · check-ins 4/6 · overdue 1 · contacts 2 · document backup 80% · next: contact_now
```

## Entrada de ejemplo

[`exemplo/checkins.json`](exemplo/checkins.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1836","porta":18360}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/analyze` | analyze the JSON payload of `exemplo/checkins.json` |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con preferencia guardada en `localStorage`.

## Límites honestos

Este es un cuaderno local sobre datos que tú escribes. **No** rastrea tu ubicación, no envía mensajes y no reemplaza a los servicios de emergencia, los avisos oficiales de viaje ni a una persona de confianza que conozca tu itinerario. En una emergencia, llama a los servicios locales.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
