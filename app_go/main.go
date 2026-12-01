// Código Inspiración — tutor educativo que usa la API de Claude (Anthropic)
// para enseñar a programar paso a paso.
//
// Sirve el frontend (incrustado en el .exe con go:embed) en
// http://127.0.0.1:8877/ y abre una ventana propia de Chrome/Edge (o el
// navegador predeterminado si no los encuentra). El puerto es fijo y
// distinto al del punto de venta (8765) para que ambas apps puedan correr a
// la vez sin chocar.
//
// Los datos (proyecto, pasos, configuración) se guardan en SQLite:
//   - Windows: %LOCALAPPDATA%\CodigoInspiracion\codigoinspiracion.db
//   - otros:   ~/.codigo_inspiracion/codigoinspiracion.db
//
// La página envía un "latido" (/api/latido) cada pocos segundos; cuando
// todas las ventanas se cierran y dejan de llegar latidos, el programa
// termina solo, para no dejar procesos huérfanos corriendo en segundo plano.
package main

import (
	"embed"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

//go:embed static
var archivosEstaticos embed.FS

const direccion = "127.0.0.1:8877"
const urlApp = "http://" + direccion + "/"

func nowUnix() int64 { return time.Now().Unix() }

func main() {
	carpeta, err := carpetaDatos()
	if err != nil {
		log.Fatal("No se pudo preparar la carpeta de datos: ", err)
	}

	// Al compilar con -ldflags "-H=windowsgui" (como se hace para el .exe
	// final) no hay consola visible en Windows, así que los registros se
	// escriben en un archivo dentro de la carpeta de datos.
	if f, err := os.OpenFile(filepath.Join(carpeta, "registro.txt"),
		os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644); err == nil {
		log.SetOutput(f)
	}

	ruta, err := rutaBaseDatos()
	if err != nil {
		log.Fatal("No se pudo determinar la ruta de la base de datos: ", err)
	}
	alm, err := abrirAlmacen(ruta)
	if err != nil {
		log.Fatal("No se pudo abrir la base de datos: ", err)
	}
	defer alm.cerrar()

	app := &servidorApp{alm: alm}

	sub, err := fs.Sub(archivosEstaticos, "static")
	if err != nil {
		log.Fatal(err)
	}
	estaticos := http.FileServer(http.FS(sub))

	mux := http.NewServeMux()
	app.registrarRutas(mux)
	mux.Handle("/", estaticos)

	ln, err := net.Listen("tcp", direccion)
	if err != nil {
		log.Fatal("No se pudo iniciar el servidor en ", direccion, ": ", err,
			"\n¿Ya hay una ventana de Código Inspiración abierta?")
	}

	go func() {
		if err := http.Serve(ln, mux); err != nil {
			log.Println("Error del servidor:", err)
		}
	}()

	log.Println("Código Inspiración escuchando en", urlApp)
	if !abrirVentana(urlApp, carpeta) {
		log.Println("No se pudo abrir ninguna ventana del navegador. Abra manualmente:", urlApp)
	}

	esperarYSalir(app)
}

// esperarYSalir da 2 minutos de gracia para el primer latido y luego
// termina el proceso en cuanto pasen 15 segundos sin que llegue ninguno
// (todas las ventanas cerradas).
func esperarYSalir(app *servidorApp) {
	inicio := time.Now()
	for {
		time.Sleep(3 * time.Second)
		u := app.ultimoLatido.Load()
		if u == 0 {
			if time.Since(inicio) > 2*time.Minute {
				log.Println("No llegó ningún latido; cerrando")
				return
			}
			continue
		}
		if time.Now().Unix()-u > 15 {
			log.Println("Ventanas cerradas; terminando")
			return
		}
	}
}
