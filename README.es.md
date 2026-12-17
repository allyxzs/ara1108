<p align="center"><img src="assets/demo.gif" alt="Demo de ARA 1108" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1108" width="120"></p>

# ARA 1108 — Apoyo de Alimentación Consciente

**Un plan cronometrado y amable para comer con atención — cuenco, temporizador y puntos de control, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1108/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1108 ofrece apoyo práctico en alimentación consciente. Describes la comida — minutos disponibles, hambre (1–10), estrés (1–5), entorno y distracciones a tu alrededor — y crea un plan cronometrado de cinco pasos: **pausar y respirar → observar la comida → primeros bocados, despacio → revisión a mitad de la comida → cerrar con gratitud**. Tus minutos se reparten de forma determinista entre los pasos (más respiración cuando el estrés es alto, más observación cuando hay poca hambre, más tiempo en los primeros bocados cuando hay mucha hambre), con puntos de control en el camino, lista del entorno contra las distracciones indicadas (teléfono, TV, computadora, trabajo, ruido, gente, notificaciones), puntuación de disposición transparente (0–100) y ajustes amables.

- Cuenco minimalista coral/rosa oscuro como héroe, con anillo temporizador visual: iniciar, pausar/continuar y reiniciar, contando el paso actual y avanzando solo
- Pasos cronometrados clicables, puntos de control, lista y ajustes — todo traducido
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1108](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. (Go, solo biblioteca estándar)

```bash
./bin/ara1108 demo                    # demo determinista (acepta --lang pt|es, --json)
./bin/ara1108 plan exemplo/sessao.json [--json] [--lang en|pt|es]
./bin/ara1108 grafico assets/grafico.svg
./bin/ara1108 serve                   # http://127.0.0.1:11080
make check
```

Ejemplo de entrada (`exemplo/sessao.json`):

```json
{ "minutesAvailable": 20, "hunger": 7, "stress": 3, "setting": "home", "distractions": ["phone", "tv"] }
```

La validación es explícita: minutos 3–90, hambre 1–10, estrés 1–5, entorno uno de `home|work|restaurant|outdoors|other`, distracciones de la lista conocida — cualquier otra cosa es un error claro (HTTP 400 en la API).

## Demo determinista

Sesión ficticia fija, fecha de referencia 2026-12-17, totalmente sin conexión:

```text
ARA 1108 — Apoyo de Alimentación Consciente (demo, 2026-12-17)
sesión: 20 minutos disponibles · hambre 7/10 · estrés 3/5 · entorno home · phone, tv
disposición: 72/100 (los ajustes amables ayudan)
pasos cronometrados:
  0:00–3:05  Pausar y respirar            3:05
  3:05–6:10  Observar la comida           3:05
  6:10–12:55  Primeros bocados, despacio   6:45
  12:55–16:55  Revisión a mitad de la comida  4:00
  16:55–20:00  Cerrar con gratitud        3:05
puntos de control:
  0:00  Apoya los cubiertos; tres respiraciones lentas antes del primer bocado.
  9:32  A mitad: ¿cuánta saciedad sientes, de 1 a 10? Ajusta el ritmo, no el juicio.
  ...
lista del entorno:
  [ ] Siéntate a comer, aunque sea poco tiempo
  [ ] Teléfono boca abajo o en otra habitación
  [ ] TV apagada, o en pausa hasta terminar
```

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1108","porta":11080}` |
| GET | `/api/demo` | plan de la demo determinista |
| POST | `/api/plan` | plan desde `{"minutesAvailable":20,"hunger":7,"stress":3,"setting":"home","distractions":["phone"]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

Las pruebas cubren el reparto exacto de minutos en muchas sesiones, ajustes y disposición, errores de validación, la API (incluidos los 400), la página trilingüe (mismo conjunto de claves i18n en EN/PT/ES) y los tres README.

## Privacidad

Funciona solo en `127.0.0.1:11080`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Esto es apoyo práctico para comer con atención — no sustituye a un profesional de salud o nutrición, **sin diagnóstico**, **sin dieta prescrita** y **sin metas calóricas**. La puntuación de disposición es una ayuda de planificación transparente, no una evaluación de salud. Si los síntomas persisten — dolor, reflujo, cambios de apetito, malestar con la comida — acude a un profesional.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
