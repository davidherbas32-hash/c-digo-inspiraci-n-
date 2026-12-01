// ventana.go
// ----------
// Lógica común para abrir la "ventana" de la app: intenta abrir Chrome o
// Edge en modo --app (sin barra de navegador, como si fuera una app nativa)
// y, si no los encuentra, cae al navegador predeterminado del sistema.
// abrirNavegadorPredeterminado vive en ventana_windows.go / ventana_otros.go
// porque el mecanismo cambia según el sistema operativo.
package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

// abrirVentana intenta abrir la app en una ventana propia de Chrome/Edge
// (--app=<url>, con un perfil propio dentro de "carpeta"); si no encuentra
// ninguno de los dos, cae al navegador predeterminado del sistema. Devuelve
// false solo si ni siquiera eso funcionó.
func abrirVentana(url, carpeta string) bool {
	perfil := filepath.Join(carpeta, "perfil_navegador")
	for _, nav := range rutasNavegadores() {
		if _, err := os.Stat(nav); err != nil {
			continue
		}
		cmd := comandoSinVentana(nav,
			"--app="+url,
			"--user-data-dir="+perfil,
			"--no-first-run",
			"--no-default-browser-check",
			"--window-size=1280,800",
		)
		if err := cmd.Start(); err != nil {
			log.Println("No se pudo abrir", nav, ":", err)
			continue
		}
		log.Println("Ventana abierta con", nav)
		go cmd.Wait()
		return true
	}
	log.Println("No se encontró Chrome ni Edge instalados; se usa el navegador predeterminado")
	return abrirNavegadorPredeterminado(url)
}

// rutasNavegadores devuelve las rutas típicas donde pueden estar instalados
// Chrome o Edge, en Windows, macOS y Linux. No es necesario que todas
// existan: abrirVentana descarta las que no estén presentes.
func rutasNavegadores() []string {
	var lista []string

	// Windows: Program Files / Program Files (x86) / carpeta del usuario.
	for _, base := range []string{
		os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"),
		os.Getenv("ProgramW6432"), os.Getenv("LOCALAPPDATA"),
	} {
		if base == "" {
			continue
		}
		lista = append(lista,
			filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
		)
	}

	// macOS: rutas estándar de instalación.
	lista = append(lista,
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
	)

	// Linux: lo que haya en el PATH.
	for _, nombre := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "microsoft-edge-stable"} {
		if ruta, err := exec.LookPath(nombre); err == nil {
			lista = append(lista, ruta)
		}
	}

	return lista
}
