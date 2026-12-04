// ejecutar_test.go
// -----------------
// Pruebas de /api/ejecutar, tanto a través del mux HTTP (httptest) como
// llamando directamente a ejecutarCodigo(). Se saltan automáticamente los
// casos cuyo intérprete/compilador no esté instalado en la máquina donde
// corren las pruebas.
package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os/exec"
	"testing"
)

func tieneEnPath(nombres ...string) bool {
	for _, n := range nombres {
		if _, err := exec.LookPath(n); err == nil {
			return true
		}
	}
	return false
}

func TestEjecutarPython(t *testing.T) {
	if !tieneEnPath("python3", "python") {
		t.Skip("python3/python no está en el PATH de este entorno")
	}
	app := nuevaAppDePrueba(t)
	mux := nuevoMux(app)

	w := peticionJSON(t, mux, http.MethodPost, "/api/ejecutar", ejecutarPeticion{
		Lenguaje: "Python",
		Codigo:   "print('hola desde python')",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("status esperado 200, obtuve %d: %s", w.Code, w.Body.String())
	}
	var r resultadoEjecucion
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	if r.CodigoSalida != 0 {
		t.Errorf("código de salida esperado 0, obtuve %d (stderr: %q)", r.CodigoSalida, r.Stderr)
	}
	if r.Stdout != "hola desde python\n" {
		t.Errorf("stdout inesperado: %q", r.Stdout)
	}
}

func TestEjecutarPythonConError(t *testing.T) {
	if !tieneEnPath("python3", "python") {
		t.Skip("python3/python no está en el PATH de este entorno")
	}
	app := nuevaAppDePrueba(t)
	mux := nuevoMux(app)

	w := peticionJSON(t, mux, http.MethodPost, "/api/ejecutar", ejecutarPeticion{
		Lenguaje: "Python",
		Codigo:   "raise ValueError('algo salió mal')",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("status esperado 200, obtuve %d: %s", w.Code, w.Body.String())
	}
	var r resultadoEjecucion
	json.Unmarshal(w.Body.Bytes(), &r)
	if r.CodigoSalida == 0 {
		t.Error("se esperaba un código de salida distinto de 0")
	}
	if r.Stderr == "" {
		t.Error("se esperaba stderr con el traceback del error")
	}
}

func TestEjecutarJavaScript(t *testing.T) {
	if !tieneEnPath("node") {
		t.Skip("node no está en el PATH de este entorno")
	}
	app := nuevaAppDePrueba(t)
	mux := nuevoMux(app)

	w := peticionJSON(t, mux, http.MethodPost, "/api/ejecutar", ejecutarPeticion{
		Lenguaje: "JavaScript",
		Codigo:   "console.log('hola desde node')",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("status esperado 200, obtuve %d: %s", w.Code, w.Body.String())
	}
	var r resultadoEjecucion
	json.Unmarshal(w.Body.Bytes(), &r)
	if r.CodigoSalida != 0 {
		t.Errorf("código de salida esperado 0, obtuve %d (stderr: %q)", r.CodigoSalida, r.Stderr)
	}
	if r.Stdout != "hola desde node\n" {
		t.Errorf("stdout inesperado: %q", r.Stdout)
	}
}

func TestEjecutarCPP(t *testing.T) {
	if !tieneEnPath("g++") {
		t.Skip("g++ no está en el PATH de este entorno")
	}
	app := nuevaAppDePrueba(t)
	mux := nuevoMux(app)

	codigo := `#include <iostream>
int main() { std::cout << "hola desde c++" << std::endl; return 0; }`
	w := peticionJSON(t, mux, http.MethodPost, "/api/ejecutar", ejecutarPeticion{
		Lenguaje: "C++",
		Codigo:   codigo,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("status esperado 200, obtuve %d: %s", w.Code, w.Body.String())
	}
	var r resultadoEjecucion
	json.Unmarshal(w.Body.Bytes(), &r)
	if r.CodigoSalida != 0 {
		t.Errorf("código de salida esperado 0, obtuve %d (stderr: %q)", r.CodigoSalida, r.Stderr)
	}
	if r.Stdout != "hola desde c++\n" {
		t.Errorf("stdout inesperado: %q", r.Stdout)
	}
}

func TestEjecutarJava(t *testing.T) {
	if !tieneEnPath("javac") || !tieneEnPath("java") {
		t.Skip("javac/java no está en el PATH de este entorno")
	}
	app := nuevaAppDePrueba(t)
	mux := nuevoMux(app)

	codigo := `public class Main { public static void main(String[] args) { System.out.println("hola desde java"); } }`
	w := peticionJSON(t, mux, http.MethodPost, "/api/ejecutar", ejecutarPeticion{
		Lenguaje: "Java",
		Codigo:   codigo,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("status esperado 200, obtuve %d: %s", w.Code, w.Body.String())
	}
	var r resultadoEjecucion
	json.Unmarshal(w.Body.Bytes(), &r)
	if r.CodigoSalida != 0 {
		t.Errorf("código de salida esperado 0, obtuve %d (stderr: %q)", r.CodigoSalida, r.Stderr)
	}
	if r.Stdout != "hola desde java\n" {
		t.Errorf("stdout inesperado: %q", r.Stdout)
	}
}

func TestEjecutarLenguajeNoSoportado(t *testing.T) {
	app := nuevaAppDePrueba(t)
	mux := nuevoMux(app)

	w := peticionJSON(t, mux, http.MethodPost, "/api/ejecutar", ejecutarPeticion{
		Lenguaje: "COBOL",
		Codigo:   "ALGO",
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status esperado 400, obtuve %d: %s", w.Code, w.Body.String())
	}
	var r map[string]string
	json.Unmarshal(w.Body.Bytes(), &r)
	if r["error"] == "" {
		t.Error("se esperaba un mensaje de error claro para un lenguaje no soportado")
	}
}

// TestEjecutarIntérpreteNoEncontrado simula (sin tocar el PATH real de la
// máquina) que falta el intérprete, llamando directamente a ejecutarCodigo
// a través de un lenguaje válido pero forzando un PATH vacío.
func TestEjecutarInterpreteNoEncontrado(t *testing.T) {
	t.Setenv("PATH", "")
	_, err := ejecutarCodigo("Python", "print('hola')")
	if err == nil {
		t.Fatal("se esperaba un error porque no hay ningún intérprete en el PATH")
	}
	var ee *errorEjecucion
	if !errors.As(err, &ee) {
		t.Fatalf("se esperaba un *errorEjecucion, obtuve %T: %v", err, err)
	}
	if ee.mensaje == "" {
		t.Error("el mensaje de error debería explicar qué instalar")
	}
}

func TestEjecutarTiempoAgotado(t *testing.T) {
	if !tieneEnPath("python3", "python") {
		t.Skip("python3/python no está en el PATH de este entorno")
	}
	// Bucle infinito corto: debe cortarse por el timeout, no colgar la prueba.
	resultado, err := ejecutarCodigo("Python", "while True:\n    pass\n")
	if err != nil {
		t.Fatalf("no se esperaba error, obtuve: %v", err)
	}
	if !resultado.TiempoAgotado {
		t.Fatal("se esperaba que la ejecución se marcara como tiempo agotado")
	}
}
