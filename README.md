# Código Inspiración

Un proyecto educativo para aprender a programar **paso a paso, con ayuda de Claude (Anthropic)**, en vez de pedirle a una IA que resuelva todo de una vez.

La idea es simple: describes tu proyecto, eliges el lenguaje (Python, C++, JavaScript, Java, C#...), Claude lo desglosa en pasos pequeños y manejables, y avanzas uno a la vez — con pistas cuando te atascas, retroalimentación antes de avanzar, y sin que la IA te quite el aprendizaje.

Este repositorio reúne las piezas del proyecto:

## 1. App de escritorio (`/app`)

Una aplicación de escritorio en **Python puro** (tkinter + `json`, sin dependencias externas), con una interfaz interactiva de tipo "punto de venta": barra lateral de navegación, panel superior tipo ticket con el progreso en vivo, y tarjetas grandes para cada paso.

Funciona en **Windows, Linux y macOS**. Se conecta directamente a la API de Claude usando tu propia clave (nunca se guarda en este repositorio ni se envía a ningún lado que no sea `api.anthropic.com`).

Ver las instrucciones completas de instalación y uso en [`app/README.md`](app/README.md).

### Qué hace

- Describes tu proyecto y eliges el lenguaje (incluye C++).
- Botón **"Generar plan con IA"**: Claude desglosa el proyecto en pasos pequeños (o puedes pegar un plan manualmente si prefieres o no tienes clave configurada).
- Trabajas un paso a la vez: pides **pistas escalonadas** sin que te den la solución completa, y pides **revisión** de tu trabajo antes de desbloquear el siguiente paso.
- Todo tu progreso se guarda localmente en JSON.
- Modelo configurable (Opus / Sonnet / Haiku); por defecto usa **Sonnet 5.5**, el más equilibrado en costo y calidad.

## 2. Skill de Claude Code (`/.claude/skills/estudio-ia`)

La misma metodología, pero para usar directamente dentro de una conversación con Claude Code: escribe `/estudio-ia` (o simplemente pide ayuda para aprender a programar paso a paso) y Claude te guía como tutor, sin resolverte todo de una vez.

## 3. Documento metodológico

La explicación completa del método (por qué funciona, plantillas de prompts reutilizables, ejemplo práctico) está publicada como documento:
[Cómo trabajar con una IA paso a paso en tus proyectos de programación](https://claude.ai/artifact/C7uT5HAJLHzmpDQqfdkAN5)

## 4. Versión web del rastreador de pasos

Una versión en el navegador del mismo rastreador de pasos (sin conexión a la API, para quien prefiera pegar el plan manualmente):
[Estudio de Código con IA — Rastreador de Pasos](https://claude.ai/artifact/XK6R8VPJQjiRm43eyp4Z5o)

---

*"Código Inspiración" es un proyecto educativo pensado como una pequeña inversión a largo plazo en aprender a programar con ayuda de la IA de Anthropic.*
