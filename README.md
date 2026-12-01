# Código Inspiración

Un proyecto educativo para aprender a programar **paso a paso, con ayuda de Claude (Anthropic)**, en vez de pedirle a una IA que resuelva todo de una vez.

La idea es simple: describes tu proyecto, eliges el lenguaje (Python, C++, JavaScript, Java, C#...), Claude lo desglosa en pasos pequeños y manejables, y avanzas uno a la vez — con pistas cuando te atascas, retroalimentación antes de avanzar, y sin que la IA te quite el aprendizaje.

Este repositorio reúne las piezas del proyecto:

## 1. App de escritorio — versión Go (`/app_go`, recomendada)

La versión principal, hecha con la **misma arquitectura que el punto de venta** del autor: un único binario en **Go** que incrusta su propio frontend (HTML/CSS/JS puro, sin frameworks) con `go:embed`, levanta un servidor local (`127.0.0.1:8877`) y abre una ventana tipo app de Chrome/Edge (sin barra de navegador). Los datos se guardan en **SQLite** (`modernc.org/sqlite`, sin cgo), y la app se conecta directamente desde tu equipo a la API de Claude con tu propia clave.

Es un **solo archivo `.exe`** para Windows (compilado con cross-compilation de Go, sin necesitar una máquina Windows), con el mismo estilo "tipo punto de venta, muy interactivo": barra lateral, panel superior tipo ticket con el progreso, tarjetas grandes por paso, tema claro/oscuro.

Ver las instrucciones completas en [`app_go/README.md`](app_go/README.md).

## 2. App de escritorio — versión Python (`/app`, alternativa)

La primera versión del proyecto, en **Python puro** (tkinter + `json`, sin dependencias externas). Misma funcionalidad e interfaz "tipo punto de venta", pero con tecnología distinta (requiere tener Python instalado, o usar el `.exe` generado con PyInstaller). Se mantiene como alternativa para quien prefiera Python o quiera estudiar esa implementación.

Ver las instrucciones completas en [`app/README.md`](app/README.md).

### Qué hacen (ambas versiones)

- Describes tu proyecto y eliges el lenguaje (incluye C++).
- Botón **"Generar plan con IA"**: Claude desglosa el proyecto en pasos pequeños (o puedes pegar un plan manualmente si prefieres o no tienes clave configurada).
- Trabajas un paso a la vez: pides **pistas escalonadas** sin que te den la solución completa, y pides **revisión** de tu trabajo antes de desbloquear el siguiente paso.
- Modelo configurable (Opus / Sonnet / Haiku); por defecto usa **Sonnet 5.5**, el más equilibrado en costo y calidad.

## 3. Skill de Claude Code (`/.claude/skills/estudio-ia`)

La misma metodología, pero para usar directamente dentro de una conversación con Claude Code: escribe `/estudio-ia` (o simplemente pide ayuda para aprender a programar paso a paso) y Claude te guía como tutor, sin resolverte todo de una vez.

## 4. Documento metodológico

La explicación completa del método (por qué funciona, plantillas de prompts reutilizables, ejemplo práctico) está publicada como documento:
[Cómo trabajar con una IA paso a paso en tus proyectos de programación](https://claude.ai/artifact/C7uT5HAJLHzmpDQqfdkAN5)

## 5. Versión web del rastreador de pasos

Una versión en el navegador del mismo rastreador de pasos (sin conexión a la API, para quien prefiera pegar el plan manualmente):
[Estudio de Código con IA — Rastreador de Pasos](https://claude.ai/artifact/XK6R8VPJQjiRm43eyp4Z5o)

---

*"Código Inspiración" es un proyecto educativo pensado como una pequeña inversión a largo plazo en aprender a programar con ayuda de la IA de Anthropic.*
