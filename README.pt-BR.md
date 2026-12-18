<p align="center"><img src="assets/demo.gif" alt="ARA 1492 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1492 logo" width="120"></p>

# ARA 1492 — Plano de Ação contra Poluição Luminosa

**Audite o brilho de cada poste, veja a luz jogada no céu e corrija os piores primeiro — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1492/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1492 é uma auditoria de poluição luminosa com plano de ação para casas e cidades. Cada luminária (poste, letreiro, luz de varanda, refletor…) recebe nota 0–100 a partir da fração de luz para cima, da blindagem, da temperatura de cor, das horas por noite e da redução já aplicada, conceito A–E e uma lista priorizada de correções: blindar, redirecionar para baixo, lâmpada mais quente (≤3000K), reduzir após o pico, horário de desligar. O resumo totaliza os lúmens desperdiçados para cima e projeta o efeito do plano (blindagem até ≤2% para cima, redução ≥30% nas luminárias fortes, teto de 10h).

- Cena de auditoria do brilho dos postes: tamanho do halo = luz desperdiçada para cima, toque num poste para inspecionar
- Plano de ação ordenado dos piores primeiro, com etiquetas de correção por luminária
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1492](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go, só biblioteca padrão)

```bash
./bin/ara1492 demo
./bin/ara1492 audit exemplo/fixtures.json
./bin/ara1492 grafico assets/grafico.svg
./bin/ara1492 serve   # http://127.0.0.1:14920
make check
```

A CLI aceita `--lang en|pt|es` (inglês por padrão).

## Demo determinística

```text
ARA 1492 — Plano de Ação contra Poluição Luminosa (demo, 2026-12-18)
- Corner shop sign             score  25.5 [E]  wasted  1890.0 lm   5000K  up 42.0%  -> blindar; lâmpada mais quente (≤3000K); reduzir após o pico; horário de desligar
- Central Avenue streetlamp    score  36.0 [E]  wasted  4200.0 lm   4000K  up 35.0%  -> blindar; lâmpada mais quente (≤3000K); reduzir após o pico; horário de desligar
- Park path bollard            score  99.8 [A]  wasted    14.4 lm   2700K  up  2.0%  -> manter como está
mean score 64.3 · wasted 7708 of 32500 lm (23.7%) · worst: Corner shop sign · 5/6 need action
plan projection: upward waste -94.1% · saves 116900 lumen-hours/night
```

## Entrada de exemplo

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline. Campos da luminária: `name`, `lumens`, `shielding` (`full_cutoff|shielded|partial|unshielded`), `color_temp_k`, `upward_percent`, `hours_per_night`, `dimming_percent`.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1492","porta":14920}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/audit` | audita `{"fixtures":[...]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1:14920`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

É uma ajuda local de planejamento a partir dos dados que você fornece; notas e projeções usam pesos ilustrativos, não uma simulação fotométrica. **Não** substitui códigos municipais de iluminação, profissionais de elétrica nem certificação oficial de céu escuro. Confira as regras locais e os requisitos de segurança antes de alterar iluminação pública ou viária.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
