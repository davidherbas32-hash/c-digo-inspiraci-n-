//go:build !windows

// ventana_otros.go
// -----------------
// Parte específica de Linux/macOS para abrir la ventana de la app.
package main

import (
	"log"
	"os/exec"
)

// comandoSinVentana en Linux/macOS no necesita nada especial: los procesos
// de consola no abren una ventana visible como en Windows.
func comandoSinVentana(nombre string, args ...string) *exec.Cmd {
	return exec.Command(nombre, args...)
}

// abrirNavegadorPredeterminado abre la URL con el navegador predeterminado
// del sistema: "open" en macOS, "xdg-open" en Linux.
func abrirNavegadorPredeterminado(url string) bool {
	for _, nombre := range []string{"xdg-open", "open"} {
		if _, err := exec.LookPath(nombre); err != nil {
			continue
		}
		if err := exec.Command(nombre, url).Start(); err != nil {
			log.Println("No se pudo abrir con", nombre, ":", err)
			continue
		}
		log.Println("Abierto con el navegador predeterminado (" + nombre + ")")
		return true
	}
	log.Println("No se encontró xdg-open ni open; abra manualmente:", url)
	return false
}
