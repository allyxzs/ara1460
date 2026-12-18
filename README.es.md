<p align="center"><img src="assets/demo.gif" alt="ARA 1460 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1460 logo" width="120"></p>

# ARA 1460 — Satellite Imagery Notebook

**Notas de escenas, cobertura de bandas y puntuaciones de usabilidad — tu cuaderno de imágenes, sin conexión.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1460/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1460 mantiene un cuaderno local de las escenas de observación de la Tierra que describes (sensor, fecha, nubes, resolución, bandas, nota), puntúa la usabilidad de cada escena con una fórmula transparente y resume escenas utilizables y cobertura de bandas.

- Interfaz en mosaico de bloques de imagen con puntuación en vivo
- Unión de cobertura de bandas de todo el cuaderno
- Gráfico SVG de calidad generado por el propio código
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión

## Interfaz

![ARA 1460](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1460 demo
./bin/ara1460 analyze exemplo/scenes.json
./bin/ara1460 grafico assets/grafico.svg
./bin/ara1460 serve   # http://127.0.0.1:14600
make check
```

## Demo determinista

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

## Entrada de ejemplo

[`exemplo/scenes.json`](exemplo/scenes.json) — Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1460","porta":14600}` |
| GET | `/api/demo` | demo determinista |
| POST | `/api/analyze` | análisis principal: `{"cloud_pct":12,"resolution_m":10,"bands":8}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Cuaderno para metadatos que tú aportas, con escenas ficticias de demostración. **No** descarga imágenes y no reemplaza los catálogos oficiales de observación de la Tierra (Copernicus, USGS, INPE) ni sus términos de licencia.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
