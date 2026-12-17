<p align="center"><img src="assets/demo.gif" alt="Demo do ARA 1108" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1108" width="120"></p>

# ARA 1108 — Apoio de Alimentação Consciente

**Um plano cronometrado e gentil para comer com atenção — tigela, timer e checkpoints, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1108/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1108 oferece suporte prático em alimentação consciente. Você descreve a refeição — minutos disponíveis, fome (1–10), estresse (1–5), ambiente e distrações ao redor — e ele monta um plano cronometrado de cinco passos: **pausar e respirar → observar a comida → primeiros bocados, devagar → checagem no meio da refeição → finalizar com gratidão**. Seus minutos são distribuídos de forma determinística entre os passos (mais respiração quando o estresse está alto, mais observação quando há pouca fome, mais tempo nos primeiros bocados quando há muita fome), com checkpoints ao longo do caminho, checklist do ambiente mirando as distrações informadas (celular, TV, computador, trabalho, ruído, pessoas, notificações), score de prontidão transparente (0–100) e ajustes gentis.

- Hero de tigela minimalista coral/rosa escuro com anel de timer visual: iniciar, pausar/continuar e reiniciar, contando o passo atual e avançando sozinho
- Passos cronometrados clicáveis, checkpoints, checklist e ajustes — tudo traduzido
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1108](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. (Go, só biblioteca padrão)

```bash
./bin/ara1108 demo                    # demo determinística (aceita --lang pt|es, --json)
./bin/ara1108 plan exemplo/sessao.json [--json] [--lang en|pt|es]
./bin/ara1108 grafico assets/grafico.svg
./bin/ara1108 serve                   # http://127.0.0.1:11080
make check
```

Exemplo de entrada (`exemplo/sessao.json`):

```json
{ "minutesAvailable": 20, "hunger": 7, "stress": 3, "setting": "home", "distractions": ["phone", "tv"] }
```

A validação é explícita: minutos 3–90, fome 1–10, estresse 1–5, ambiente um de `home|work|restaurant|outdoors|other`, distrações da lista conhecida — qualquer outra coisa é erro claro (HTTP 400 na API).

## Demo determinística

Sessão fictícia fixa, data de referência 2026-12-17, totalmente offline:

```text
ARA 1108 — Apoio de Alimentação Consciente (demo, 2026-12-17)
sessão: 20 minutos disponíveis · fome 7/10 · estresse 3/5 · ambiente home · phone, tv
prontidão: 72/100 (ajustes gentis ajudam)
passos cronometrados:
  0:00–3:05  Pausar e respirar            3:05
  3:05–6:10  Observar a comida            3:05
  6:10–12:55  Primeiros bocados, devagar   6:45
  12:55–16:55  Checagem no meio da refeição  4:00
  16:55–20:00  Finalizar com gratidão      3:05
checkpoints:
  0:00  Apoie os talheres; três respirações lentas antes do primeiro bocado.
  9:32  Na metade: quanta saciedade você sente, de 1 a 10? Ajuste o ritmo, não o julgamento.
  ...
checklist do ambiente:
  [ ] Sente-se para comer, mesmo que por pouco tempo
  [ ] Celular virado para baixo ou em outro cômodo
  [ ] TV desligada, ou pausada até terminar
```

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1108","porta":11080}` |
| GET | `/api/demo` | plano da demo determinística |
| POST | `/api/plan` | plano a partir de `{"minutesAvailable":20,"hunger":7,"stress":3,"setting":"home","distractions":["phone"]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

Os testes cobrem a alocação exata de minutos em muitas sessões, ajustes e prontidão, erros de validação, a API (incluindo 400s), a página trilíngue (mesmo conjunto de chaves i18n em EN/PT/ES) e os três READMEs.

## Privacidade

Roda só em `127.0.0.1:11080`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Isto é apoio prático para comer com atenção — não substitui profissional de saúde ou nutrição, **sem diagnóstico**, **sem dieta prescrita** e **sem metas calóricas**. O score de prontidão é um auxílio de planejamento transparente, não uma avaliação de saúde. Se sintomas persistirem — dor, refluxo, mudanças de apetite, sofrimento com a comida — procure um profissional.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
