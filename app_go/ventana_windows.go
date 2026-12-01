//go:build windows

// ventana_windows.go
// -------------------
// Parte específica de Windows para abrir la ventana de la app: lanza los
// procesos auxiliares (Chrome/Edge o el navegador predeterminado) sin
// mostrar una ventana de consola negra, usando HideWindow.
package main

import (
	"log"
	"os/exec"
	"syscall"
)

// comandoSinVentana prepara un *exec.Cmd que, al ejecutarse en Windows, no
// muestra ninguna ventana de consola (CREATE_NO_WINDOW).
func comandoSinVentana(nombre string, args ...string) *exec.Cmd {
	cmd := exec.Command(nombre, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return cmd
}

// abrirNavegadorPredeterminado abre la URL con el navegador predeterminado
// del sistema, vía rundll32 (el mecanismo estándar de Windows para esto).
func abrirNavegadorPredeterminado(url string) bool {
	if err := comandoSinVentana("rundll32", "url.dll,FileProtocolHandler", url).Start(); err != nil {
		log.Println("No se pudo abrir el navegador predeterminado:", err)
		return false
	}
	log.Println("Abierto con el navegador predeterminado")
	return true
}
