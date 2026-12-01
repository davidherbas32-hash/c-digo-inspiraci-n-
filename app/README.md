# Código Inspiración — Estudio de Código con IA

Aplicación de escritorio para aprender a programar construyendo un proyecto
real, un paso a la vez, con ayuda directa de **Claude** (la IA de
[Anthropic](https://www.anthropic.com/)).

**Código Inspiración** es un proyecto educativo que usa la API de Claude
para enseñar a programar paso a paso. Está hecho como una pequeña
*inversión a largo plazo* en aprender a programar con ayuda de IA, y como
una forma de reconocer el trabajo de Anthropic al hacer que Claude sea
accesible para proyectos como este.

Escrita **100% en Python estándar**: usa `tkinter` para la interfaz,
`json`/`pathlib` para guardar tu progreso, y `urllib` (de la librería
estándar) para hablar directamente con la API de Anthropic. **No necesitas
instalar nada con `pip`**: ni el SDK oficial de Anthropic ni ninguna otra
librería externa. Funciona igual en **Windows, macOS y Linux**.

## La metodología

1. Describes tu proyecto en la sección **Proyecto**: en qué consiste, qué
   quieres construir, y eliges el lenguaje de programación (Python, C++,
   JavaScript, Java, C#, u otro).
2. En la sección **Plan de pasos**, tienes dos opciones:
   - Pulsar **"✨ Generar plan con IA"** para que Claude divida tu proyecto
     en 5 a 10 pasos pequeños y educativos automáticamente (necesitas haber
     configurado tu clave de API primero).
   - O pegar manualmente un plan de pasos que ya te haya dado Claude (o
     cualquier otra IA) en otra conversación.
3. En la sección **Progreso** trabajas un paso a la vez: lo programas,
   escribes tus notas/código, y puedes:
   - Pulsar **"💡 Pedir una pista"**: Claude te da una pista que se va
     haciendo más concreta cada vez que la pides en el mismo paso (nunca te
     da la solución completa).
   - Pulsar **"✅ Revisar mi trabajo"**: Claude revisa tus notas/código y te
     dice si vas bien o qué deberías revisar.
   - Marcar el paso como completado, lo que desbloquea el siguiente paso.

Así evitas saltarte pasos y aprendes de verdad, con retroalimentación real
de una IA, en vez de solo copiar código.

## Conectar tu propia clave de la API de Anthropic

Esta app **se conecta directamente desde tu computadora** a
`api.anthropic.com`. Tu clave de API:

- Se guarda **solo en un archivo local de configuración en tu propio
  equipo** (nunca junto al código fuente, nunca hardcodeada).
- **Nunca se envía a ningún servidor que no sea `api.anthropic.com`.**
- Se muestra oculta (como una contraseña) en la pantalla de Configuración,
  con un botón para mostrarla/ocultarla si quieres verificarla.

### Cómo conseguir tu clave

1. Ve a **<https://console.anthropic.com/>** y crea una cuenta (o inicia
   sesión) si todavía no tienes una.
2. Genera una clave de API (API key) desde el panel de la consola.
3. Copia esa clave y pégala en la sección **Configuración** de esta app.
4. Elige el modelo que prefieras (Sonnet 5.5 viene marcado como
   recomendado) y pulsa **"Probar conexión"** para confirmar que todo
   funciona.

### Costo del uso de la API

**Usar la API de Claude tiene un costo según cuánto la uses** — no es
gratis, se paga por tokens de entrada y salida, según la tabla de precios
de Anthropic. Como referencia (precios por millón de tokens):

| Modelo | Uso recomendado en esta app | Entrada | Salida |
|---|---|---|---|
| `claude-opus-5-5` | Máxima calidad, para quien no le importa pagar más | $4.00 | $20.00 |
| `claude-sonnet-5-5` (**recomendado**) | Buen equilibrio costo/calidad para esta app | $2.00 | $10.00 |
| `claude-haiku-5-5` | La opción más económica y rápida | $0.10 | $0.50 |

Revisa tu consumo real y tu saldo en <https://console.anthropic.com/>. La
app nunca hace llamadas a la API sin que tú pulses explícitamente un botón
("Generar plan con IA", "Pedir una pista", "Revisar mi trabajo" o "Probar
conexión").

## Requisitos

- Python 3.8 o superior.
- El módulo `tkinter` (incluido de forma nativa con Python en Windows y
  macOS). En algunas distribuciones de Linux (Ubuntu, Debian) puede que
  falte y haya que instalar el paquete del sistema:

  ```bash
  sudo apt-get install python3-tk
  ```

  Esto **no** es un paquete de pip, es un paquete del sistema operativo. No
  se requiere ningún `pip install` para usar esta app: toda la app (incluida
  la conexión con Claude) usa solo la librería estándar de Python
  (`tkinter`, `json`, `pathlib`, `urllib`, `threading`).

## Cómo instalar y ejecutar en Windows

1. Instala Python desde <https://www.python.org/downloads/> si no lo
   tienes (marca la casilla "Add Python to PATH" durante la instalación;
   el instalador oficial de Windows ya incluye `tkinter`, no necesitas
   nada adicional).
2. Descarga y descomprime el archivo `estudio_ia_app.zip` en la carpeta que
   prefieras (por ejemplo, en tu escritorio o en Documentos).
3. Abre el **Símbolo del sistema** (o PowerShell) dentro de esa carpeta
   (puedes escribir `cmd` en la barra de direcciones del Explorador de
   archivos estando dentro de la carpeta, y presionar Enter).
4. Ejecuta:

   ```bat
   python main.py
   ```

   (Si el comando `python` no se reconoce, prueba con `py main.py`).
5. Se abrirá la ventana de la app. Ve a **Configuración** para pegar tu
   clave de la API de Anthropic (ver la sección de arriba), y luego a
   **Proyecto** para empezar.

La clave se guarda en `%APPDATA%\CodigoInspiracion\estudio_ia_config.json`
(una carpeta estándar de configuración de Windows); el progreso de tu
proyecto se guarda junto a los archivos de la app, en
`estudio_ia_datos.json`.

## Cómo instalar y ejecutar en Linux / macOS

1. Verifica que tienes Python 3 instalado (`python3 --version`); en
   Linux, instala `tkinter` si falta (ver arriba).
2. Descarga y descomprime `estudio_ia_app.zip` en la carpeta que
   prefieras.
3. Abre una terminal dentro de esa carpeta y ejecuta:

   ```bash
   python3 main.py
   ```

4. Ve a **Configuración** para pegar tu clave de la API de Anthropic, y
   luego a **Proyecto** para empezar.

En Linux/macOS, la clave se guarda en
`~/.estudio_ia/estudio_ia_config.json`.

## Estructura del proyecto

```
estudio_ia_app/
├── main.py              Punto de entrada: ejecuta "python3 main.py"
├── app.py               Toda la interfaz grafica (tkinter) y la logica de la app
├── api_claude.py         Cliente HTTP minimo (urllib) para la API de mensajes de Anthropic
├── config.py             Configuracion local (clave de API + modelo elegido), separada del progreso
├── storage.py            Funciones para guardar/cargar el progreso del proyecto en JSON
├── test_api_claude.py    Pruebas unitarias del cliente de la API (con red simulada, sin gastar creditos)
├── ejemplo_datos.json    Ejemplo de la estructura de datos usada para el progreso
└── README.md             Este archivo
```

## Persistencia de datos

Hay **dos archivos separados**, a propósito:

- **Progreso del proyecto** (`estudio_ia_datos.json`, junto a `main.py`):
  tu proyecto, tus pasos, tus notas y tu tema claro/oscuro. Se guarda
  automáticamente cada vez que marcas un paso, escribes una nota, o cambias
  de tema. También puedes guardar manualmente con el botón **Guardar**.
- **Configuración de la API** (`estudio_ia_config.json`, en la carpeta de
  configuración de tu usuario — ver arriba): tu clave de Anthropic y el
  modelo elegido. Nunca se mezcla con el progreso de tu proyecto, y nunca
  viaja fuera de tu equipo salvo hacia `api.anthropic.com`.

Ambos son JSON plano, así que puedes abrirlos con cualquier editor de texto
si quieres revisarlos. `ejemplo_datos.json` muestra la estructura exacta
del progreso de un proyecto:

```json
{
  "version": 2,
  "proyecto": {"nombre": "...", "descripcion": "...", "lenguaje": "Python"},
  "pasos": [
    {
      "numero": 1,
      "titulo": "...",
      "descripcion": "...",
      "criterio_completado": "...",
      "completado": true,
      "nota": "...",
      "ayuda_solicitada": 0
    }
  ],
  "paso_actual": 3,
  "tema": "claro"
}
```

## Funcionalidades principales

- **Conexión real con la API de Claude** (Anthropic), usando solo
  `urllib` de la librería estándar — sin SDKs externos:
  - Generar el plan de pasos de un proyecto automáticamente.
  - Pedir pistas escalonadas (cada vez más concretas) para el paso actual.
  - Pedir retroalimentación sobre tus notas/código del paso actual.
  - Probar la conexión con tu clave desde la pantalla de Configuración.
  - Todas las llamadas corren en un hilo aparte (`threading`) para que la
    interfaz nunca se congele mientras Claude responde.
- **Diseño "tipo punto de venta", muy interactivo**:
  - Barra lateral fija con navegación entre Proyecto, Plan de pasos,
    Progreso, Configuración y Acerca de.
  - Panel superior tipo "ticket de caja" que siempre muestra el proyecto
    activo, el lenguaje, "Paso X de N" y una barra de progreso animada con
    porcentaje.
  - Tarjetas grandes y coloridas (como productos de un punto de venta)
    para estadísticas rápidas y para cada paso del plan.
  - Botones grandes con buen contraste, efecto hover y efecto de click.
  - Transiciones animadas simples al cambiar de sección o de paso.
- Soporta **Python, C++, JavaScript, Java, C# u Otro** como lenguaje del
  proyecto.
- Alternar entre tema claro y oscuro en caliente, sin reiniciar la app (la
  paleta tipo punto de venta se adapta a ambos).
- Fuente con buen soporte multiplataforma: usa "Segoe UI" si está
  disponible (Windows) y cae automáticamente a "Helvetica" o la fuente por
  defecto del sistema en caso contrario (Linux/macOS).
- Botón "Exportar progreso", que genera un `.json` y un `.txt` resumen en
  la carpeta que elijas.
- Botón "Nuevo proyecto" con confirmación, para no perder datos por
  accidente.
- Panel de ayuda colapsable que explica la metodología.

## Pruebas

Las pruebas automatizadas **no gastan créditos reales de la API**: usan
`unittest.mock.patch` sobre `urllib.request.urlopen` para simular
respuestas (éxito, clave inválida 401, límite de uso 429, petición mal
formada 400, error de servidor 5xx, y JSON malformado o con texto extra
alrededor).

```bash
python3 -m unittest test_api_claude -v
```

## Notas de seguridad

- El código fuente **no contiene ninguna clave de API real**. La clave la
  escribe el propio usuario en la pantalla de Configuración y se guarda
  únicamente en su equipo.
- La app solo hace peticiones de red hacia `api.anthropic.com`, y
  únicamente cuando el usuario pulsa un botón que explícitamente lo
  requiere.
- Todo el código usa exclusivamente la librería estándar de Python
  (`tkinter`, `json`, `os`, `sys`, `pathlib`, `urllib`, `threading`). No
  hay dependencias externas que instalar con `pip`.
- La ventana es redimensionable y se adapta al tamaño que le den.
