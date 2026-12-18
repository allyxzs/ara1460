<p align="center"><img src="assets/demo.gif" alt="ARA 1460 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1460 logo" width="120"></p>

# ARA 1460 — Satellite Imagery Notebook

**Notas de cenas, cobertura de bandas e pontuações de usabilidade — seu caderno de imagens, offline.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1460/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1460 mantém um caderno local das cenas de observação da Terra que você descreve (sensor, data, nuvens, resolução, bandas, nota), pontua a usabilidade de cada cena com fórmula transparente e resume cenas utilizáveis e cobertura de bandas.

- Interface em mosaico de blocos de imagem com pontuação ao vivo
- União de cobertura de bandas de todo o caderno
- Gráfico SVG de qualidade gerado pelo próprio código
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline

## Interface

![ARA 1460](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1460 demo
./bin/ara1460 analyze exemplo/scenes.json
./bin/ara1460 grafico assets/grafico.svg
./bin/ara1460 serve   # http://127.0.0.1:14600
make check
```

## Demo determinística

```text
ARA 1460 — Satellite Imagery Notebook (demo, 2026-12-18, fictional)
- S2-DEMO-01  Sentinel-2-like  cloud    8% ·  10 m · 5 bands · score 96 (excellent)
- LC-DEMO-02  Landsat-like     cloud   34% ·  30 m · 6 bands · score 64 (good)
- S2-DEMO-03  Sentinel-2-like  cloud   15% ·  10 m · 4 bands · score 87 (excellent)
- CB-DEMO-04  CBERS-like       cloud   62% ·  20 m · 4 bands · score 33 (poor)
- S1-DEMO-05  SAR-like         cloud    0% ·  20 m · 2 bands · score 98 (excellent)
- S2-DEMO-06  Sentinel-2-like  cloud   19% ·  10 m · 5 bands · score 84 (excellent)
6 scenes · usable 4 · bands covered 9 · best S1-DEMO-05
```

## Entrada de exemplo

[`exemplo/scenes.json`](exemplo/scenes.json) — Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1460","porta":14600}` |
| GET | `/api/demo` | demo determinística |
| POST | `/api/analyze` | análise principal: `{"cloud_pct":12,"resolution_m":10,"bands":8}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Caderno para metadados que você fornece, com cenas fictícias de demonstração. **Não** baixa imagens e não substitui catálogos oficiais de observação da Terra (Copernicus, USGS, INPE) nem seus termos de licença.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
