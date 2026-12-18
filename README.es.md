<p align="center"><img src="assets/demo.gif" alt="ARA 1492 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1492 logo" width="120"></p>

# ARA 1492 — Plan de Acción contra la Contaminación Lumínica

**Audita el resplandor de cada farola, ve la luz lanzada al cielo y corrige las peores primero — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1492/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1492 es una auditoría de contaminación lumínica con plan de acción para hogares y ciudades. Cada luminaria (farola, letrero, luz de porche, foco…) recibe una nota 0–100 según su fracción de luz hacia arriba, apantallamiento, temperatura de color, horas por noche y atenuación ya aplicada, grado A–E y una lista priorizada de correcciones: apantallarla, redirigir hacia abajo, lámpara más cálida (≤3000K), atenuar tras el pico, horario de apagado. El resumen totaliza los lúmenes desperdiciados hacia arriba y proyecta el efecto del plan (apantallamiento hasta ≤2% hacia arriba, atenuación ≥30% en luminarias potentes, tope de 10h).

- Escena de auditoría del resplandor de farolas: tamaño del halo = luz desperdiciada hacia arriba, toca una farola para inspeccionarla
- Plan de acción ordenado de peores primero, con etiquetas de corrección por luminaria
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1492](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go, solo biblioteca estándar)

```bash
./bin/ara1492 demo
./bin/ara1492 audit exemplo/fixtures.json
./bin/ara1492 grafico assets/grafico.svg
./bin/ara1492 serve   # http://127.0.0.1:14920
make check
```

La CLI acepta `--lang en|pt|es` (inglés por defecto).

## Demo determinista

```text
ARA 1492 — Plan de Acción contra la Contaminación Lumínica (demo, 2026-12-18)
- Corner shop sign             score  25.5 [E]  wasted  1890.0 lm   5000K  up 42.0%  -> apantallarla; lámpara más cálida (≤3000K); atenuar tras el pico; horario de apagado
- Central Avenue streetlamp    score  36.0 [E]  wasted  4200.0 lm   4000K  up 35.0%  -> apantallarla; lámpara más cálida (≤3000K); atenuar tras el pico; horario de apagado
- Park path bollard            score  99.8 [A]  wasted    14.4 lm   2700K  up  2.0%  -> mantener como está
mean score 64.3 · wasted 7708 of 32500 lm (23.7%) · worst: Corner shop sign · 5/6 need action
plan projection: upward waste -94.1% · saves 116900 lumen-hours/night
```

## Entrada de ejemplo

Consulta [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión. Campos de la luminaria: `name`, `lumens`, `shielding` (`full_cutoff|shielded|partial|unshielded`), `color_temp_k`, `upward_percent`, `hours_per_night`, `dimming_percent`.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1492","porta":14920}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/audit` | audita `{"fixtures":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1:14920`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Es una ayuda local de planificación a partir de los datos que aportas; las notas y proyecciones usan pesos ilustrativos, no una simulación fotométrica. **No** sustituye los códigos municipales de alumbrado, a los profesionales eléctricos ni la certificación oficial de cielo oscuro. Revisa las normas locales y los requisitos de seguridad antes de cambiar el alumbrado público o vial.

## Licencia

MIT © 2026 allyxzs. Consulta [LICENSE](LICENSE).
