<p align="center"><img src="assets/demo.gif" alt="ARA 1836 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1836 logo" width="120"></p>

# ARA 1836 — Solo Travel Safety Notebook

**Faróis de check-in, contatos de confiança e cópias de documentos — um caderno de segurança calmo para viajar sozinho.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1836/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1836 transforma seu plano de viagem solo em uma pontuação de prontidão: check-ins feitos ou atrasados, tempo desde o último sinal, cobertura de contatos de confiança e cópias de documentos. Ele aponta a próxima ação mais importante.

- Interface escura premium única, com metáfora, paleta e layout próprios
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código
- Zero dependências — só biblioteca padrão

## Interface

![ARA 1836](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1836 demo
./bin/ara1836 check exemplo/checkins.json
./bin/ara1836 grafico assets/grafico.svg
./bin/ara1836 serve   # http://127.0.0.1:18360
make check
```

## Demo determinística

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

## Entrada de exemplo

[`exemplo/checkins.json`](exemplo/checkins.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1836","porta":18360}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/analyze` | analyze the JSON payload of `exemplo/checkins.json` |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com preferência salva em `localStorage`.

## Limites honestos

Este é um caderno local sobre dados que você digita. Ele **não** rastreia sua localização, não envia mensagens e não substitui serviços de emergência, alertas oficiais de viagem nem uma pessoa de confiança que conheça seu roteiro. Em emergência, ligue para os serviços locais.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
