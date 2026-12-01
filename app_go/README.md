# Código Inspiración — 🐹 hecho en Go

**Código Inspiración** es una aplicación de escritorio **escrita en Go**
para aprender a programar construyendo un proyecto real, un paso a la vez,
con ayuda directa de **Claude** (la IA de [Anthropic](https://www.anthropic.com/)).

Un **único binario en Go** (sin Python, sin Node, sin runtime que instalar):
trae su propio servidor HTTP local y su interfaz web (HTML/CSS/JS vanilla)
incrustados dentro del mismo `.exe` con `go:embed`, y abre una ventana
propia de Chrome/Edge en modo `--app=` (sin barra de navegador, como una
app nativa) — la misma arquitectura que usa el **punto de venta en Go** del
propio autor, aplicada aquí a un proyecto educativo.

**Código Inspiración** es un proyecto educativo que usa la API de Claude
para enseñar a programar paso a paso. Está hecho como una pequeña
*inversión a largo plazo* en aprender a programar con ayuda de IA.

> Nota: existe también una versión alternativa en Python/`tkinter` en
> `../app/`, con la misma idea pero otra tecnología de base. Esta carpeta
> (`app_go/`) es la versión **recomendada**: un solo `.exe` nativo en Go,
> sin ningún Python involucrado.

## Cómo funciona por dentro

- Backend en **Go** (librería estándar: `net/http`, `database/sql`), sin
  frameworks de frontend: el HTML/CSS/JS es completamente vanilla.
- El frontend (`static/`) se incrusta dentro del binario con `//go:embed
  static`, así que el `.exe` final es un solo archivo, sin instalador y sin
  dependencias externas en tiempo de ejecución.
- Levanta un servidor HTTP local en `127.0.0.1:8877` (puerto fijo, distinto
  al 8765 que usa el punto de venta del mismo usuario, para que ambas apps
  puedan correr a la vez sin chocar).
- Abre la "ventana" de la app intentando ejecutar Chrome o Edge con la
  bandera `--app=http://127.0.0.1:8877/` (más `--user-data-dir` con un
  perfil propio, `--no-first-run`, `--no-default-browser-check`,
  `--window-size=1280,800`); si no encuentra ninguno de los dos instalados,
  cae a abrir la URL con el navegador predeterminado del sistema.
- Persiste todos los datos en **SQLite**, usando `modernc.org/sqlite` (una
  implementación de SQLite en **Go puro, sin cgo**). Esto es importante
  porque permite compilar el `.exe` de Windows directamente desde Linux con
  `GOOS=windows GOARCH=amd64 go build`, sin necesitar un compilador C
  cruzado ni una máquina Windows.
- El frontend habla con el backend exclusivamente vía `fetch()` a una API
  JSON propia bajo `/api/...`.
- La página envía un "latido" (`fetch('/api/latido')`) cada pocos segundos;
  si el backend deja de recibir latidos por más de ~15 segundos (todas las
  ventanas se cerraron), el proceso del servidor termina solo, para no
  dejar procesos huérfanos corriendo en segundo plano.

## La metodología

1. Describes tu proyecto en la sección **Proyecto**: en qué consiste, qué
   quieres construir, y eliges el lenguaje de programación (Python, C++,
   JavaScript, Java, C#, u Otro).
2. En la sección **Plan de pasos**, tienes dos opciones:
   - Pulsar **"✨ Generar plan con IA"** para que Claude divida tu proyecto
     en 5 a 10 pasos pequeños y educativos automáticamente (necesitas haber
     configurado tu clave de API primero).
   - O pegar manualmente un plan de pasos (una línea = un paso) que ya te
     haya dado Claude (o cualquier otra IA) en otra conversación.
3. En la sección **Progreso** trabajas un paso a la vez: escribes tus
   notas/código, y puedes:
   - Pulsar **"💡 Pedir una pista"**: Claude te da una pista que se va
     haciendo más concreta cada vez que la pides en el mismo paso (nunca te
     da la solución completa).
   - Pulsar **"✅ Revisar mi trabajo"**: Claude revisa tus notas/código y te
     dice si vas bien o qué deberías revisar.
   - Marcar el paso como completado, lo que desbloquea el siguiente paso
     (los pasos futuros se ven bloqueados hasta llegar a ellos).

## Conectar tu propia clave de la API de Anthropic

Esta app **se conecta directamente desde tu computadora** a
`api.anthropic.com`. Tu clave de API:

- Se guarda **solo en la base de datos local de tu propio equipo** (ver
  "Dónde se guardan los datos" abajo), nunca junto al código fuente, nunca
  hardcodeada. Antes de guardarse se pasa por una ofuscación básica (XOR +
  base64, ver `cifrado.go`) para que no quede como texto plano evidente
  dentro del archivo `.db`; esto **no** es un cifrado criptográfico fuerte,
  solo evita que se vea "a simple vista" si alguien abre el archivo.
- **Nunca se envía a ningún servidor que no sea `api.anthropic.com`**, y
  **nunca se incluye en ninguna respuesta JSON de la API** del backend (ver
  las pruebas en `handlers_test.go`, que verifican explícitamente esto).
- Se muestra oculta (como una contraseña) en la pantalla de Configuración,
  con un botón para mostrarla/ocultarla si quieres verificarla.

### Cómo conseguir tu clave

1. Ve a **<https://console.anthropic.com/>** y crea una cuenta (o inicia
   sesión) si todavía no tienes una.
2. Genera una clave de API (API key) desde el panel de la consola.
3. Copia esa clave y pégala en la sección **Configuración** de esta app.
4. Elige el modelo que prefieras (Sonnet 5.5 viene marcado como
   recomendado) y pulsa **"Probar conexión"** para confirmar que todo
   funciona (esa prueba usa `max_tokens=16`, así que casi no cuesta nada).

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

## Cómo usarla en Windows (ya compilada)

1. Ejecuta `CodigoInspiracion.exe` (doble clic). No necesita Python, Node,
   ni ningún otro programa instalado: todo (servidor, frontend y base de
   datos) está dentro de ese único archivo.
   - Si Windows muestra un aviso de SmartScreen por ser un ejecutable sin
     firma digital, pulsa "Más información" y luego "Ejecutar de todas
     formas" — es normal en programas nuevos sin certificado comercial.
2. Se abrirá una ventana (Chrome o Edge en modo app, sin barra de
   navegador; o tu navegador predeterminado si no tienes ninguno de los
   dos instalados).
3. Ve a **Configuración** para pegar tu clave de la API de Anthropic y
   elegir el modelo, y luego a **Proyecto** para empezar.

## Cómo compilar desde el código fuente

Requiere **Go 1.22 o superior** (se desarrolló y probó con Go 1.24).

```bash
cd app_go
go mod download
go build .                 # genera un binario nativo para tu sistema actual
```

### Compilar el `.exe` de Windows desde Linux/macOS (cross-compilation)

Como `modernc.org/sqlite` es una implementación de SQLite en **Go puro**
(sin cgo), se puede generar el `.exe` de 64 bits de Windows directamente
desde Linux o macOS, sin ningún compilador C cruzado ni máquina Windows:

```bash
GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui" -o CodigoInspiracion.exe .
```

La bandera `-ldflags "-H=windowsgui"` hace que el `.exe` sea una aplicación
de ventana (no abre una consola negra al ejecutarse); por eso los
registros de la app se escriben en un archivo `registro.txt` (ver "Dónde
se guardan los datos" abajo) en vez de imprimirse en una consola.

## Dónde se guardan los datos

Todo (proyecto, pasos, progreso, clave de API ofuscada, modelo elegido,
tema claro/oscuro) se guarda en **una sola base de datos SQLite**:

- **Windows**: `%LOCALAPPDATA%\CodigoInspiracion\codigoinspiracion.db`
- **Linux/macOS**: `~/.codigo_inspiracion/codigoinspiracion.db`

En la misma carpeta se guarda también:
- `registro.txt`: el registro (log) de la app, útil para depurar si algo
  falla (sobre todo en Windows, donde no hay consola visible).
- `perfil_navegador/`: el perfil propio de Chrome/Edge que usa la ventana
  en modo `--app=`, separado de tu perfil normal del navegador.

Puedes borrar toda esa carpeta en cualquier momento para empezar de cero
(perderás tu proyecto y progreso guardados, pero no afecta a nada más de
tu computadora).

## Estructura del proyecto

```
app_go/
├── main.go               Punto de entrada: embed del frontend, servidor HTTP,
│                         "latido"/watchdog que cierra el proceso solo
├── datos.go              Esquema de SQLite y funciones CRUD (proyecto, pasos, config)
├── api_claude.go         Cliente HTTP (net/http) para la API de mensajes de Anthropic
├── api_claude_test.go    Pruebas del cliente de la API con httptest (sin red real)
├── handlers.go           Manejadores HTTP de la API JSON ("/api/...")
├── handlers_test.go       Pruebas de extremo a extremo de la API HTTP (SQLite temporal)
├── cifrado.go             Ofuscación básica (XOR + base64) de la clave de API
├── ventana.go             Lógica común para abrir la ventana (Chrome/Edge/predeterminado)
├── ventana_windows.go     Apertura de ventana específica de Windows (sin consola negra)
├── ventana_otros.go       Apertura de ventana específica de Linux/macOS
├── static/
│   ├── index.html         Toda la interfaz (barra lateral, ticket, secciones)
│   ├── css/estilo.css     Diseño "tipo punto de venta": tarjetas, temas, animaciones
│   └── js/app.js          Lógica del frontend: fetch() a la API, latido, navegación
├── go.mod / go.sum
├── CodigoInspiracion.exe  Ejecutable de Windows ya compilado (cross-compilado desde Linux)
└── README.md              Este archivo
```

## La API de la aplicación (`/api/...`)

Todos los endpoints devuelven JSON y viven bajo `/api/`. La clave de API
real **nunca** aparece en ninguna respuesta.

| Método | Ruta | Qué hace |
|---|---|---|
| GET | `/api/estado` | Proyecto activo, pasos, paso actual, tema, si hay clave configurada |
| POST | `/api/proyecto` | Crea/actualiza el proyecto (nombre, descripción, lenguaje) |
| POST | `/api/plan/generar` | Pide a Claude el desglose de pasos del proyecto activo |
| POST | `/api/plan/manual` | Guarda un plan pegado a mano (una línea = un paso) |
| POST | `/api/paso/{numero}/pista` | Pide una pista escalonada para ese paso |
| POST | `/api/paso/{numero}/revisar` | Pide retroalimentación sobre la nota/código del paso |
| POST | `/api/paso/{numero}/completar` | Marca el paso como completado y avanza el paso actual |
| GET | `/api/config` | Modelo elegido y si hay clave configurada (nunca la clave real) |
| POST | `/api/config` | Guarda la clave de API y/o el modelo elegido |
| POST | `/api/config/probar` | Llamada mínima a la API para confirmar que la clave funciona |
| POST | `/api/tema` | Cambia y guarda el tema claro/oscuro |
| POST | `/api/latido` | Heartbeat: avisa que la ventana sigue abierta |
| GET | `/api/exportar` | Descarga el proyecto + progreso como JSON |

## Pruebas

Las pruebas automatizadas **no gastan créditos reales de la API**: usan
`httptest.Server` para simular respuestas de Anthropic (éxito, clave
inválida 401, límite de uso 429, petición mal formada 400, error de
servidor 5xx, y JSON malformado o con texto extra alrededor), y
`httptest.NewRequest`/`ServeMux` con una base de datos SQLite temporal
(`t.TempDir()`) para probar la API HTTP de extremo a extremo.

```bash
go test ./... -v
```

Para probar manualmente el servidor sin abrir la ventana gráfica:

```bash
go build -o CodigoInspiracion_linux .
./CodigoInspiracion_linux &
curl -X POST http://127.0.0.1:8877/api/proyecto \
  -H 'Content-Type: application/json' \
  -d '{"nombre":"Mi proyecto","descripcion":"...","lenguaje":"Python"}'
curl http://127.0.0.1:8877/api/estado
```

## Notas de seguridad

- El código fuente **no contiene ninguna clave de API real** (las pruebas
  usan valores de ejemplo claramente falsos, como
  `"sk-ant-super-secreta-12345"`, solo para verificar que nunca se filtran).
- La app solo hace peticiones de red hacia `api.anthropic.com`, y
  únicamente cuando el usuario pulsa un botón que explícitamente lo
  requiere.
- El servidor HTTP escucha solo en `127.0.0.1` (no en `0.0.0.0`), así que
  no es accesible desde otras computadoras de la red.
- La clave de API se ofusca antes de guardarse en SQLite (ver
  "Conectar tu propia clave" arriba) y nunca se incluye en ninguna
  respuesta JSON de la API del backend.
