// handlers_test.go
// -----------------
// Pruebas de extremo a extremo de la API HTTP usando httptest.NewServer
// contra una base SQLite temporal, y mockeando la API de Claude con
// httptest.Server (nunca se usa una clave real).
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func nuevaAppDePrueba(t *testing.T) *servidorApp {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "prueba.db")
	alm, err := abrirAlmacen(ruta)
	if err != nil {
		t.Fatalf("no se pudo abrir la base de datos de prueba: %v", err)
	}
	t.Cleanup(func() { alm.cerrar() })
	return &servidorApp{alm: alm}
}

func nuevoMux(app *servidorApp) *http.ServeMux {
	mux := http.NewServeMux()
	app.registrarRutas(mux)
	return mux
}

func peticionJSON(t *testing.T, mux *http.ServeMux, metodo, ruta string, cuerpo any) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if cuerpo != nil {
		datos, err := json.Marshal(cuerpo)
		if err != nil {
			t.Fatalf("no se pudo codificar el body: %v", err)
		}
		r = httptest.NewRequest(metodo, ruta, bytes.NewReader(datos))
		r.Header.Set("Content-Type", "application/json")
	} else {
		r = httptest.NewRequest(metodo, ruta, nil)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}

func TestEstadoInicialSinProyecto(t *testing.T) {
	app := nuevaAppDePrueba(t)
	mux := nuevoMux(app)

	w := peticionJSON(t, mux, http.MethodGet, "/api/estado", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status esperado 200, obtuve %d: %s", w.Code, w.Body.String())
	}
	var r estadoRespuesta
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	if r.Proyecto != nil {
		t.Errorf("se esperaba proyecto nulo, obtuve %+v", r.Proyecto)
	}
	if r.ClaveConfigurada {
		t.Errorf("no se esperaba clave configurada")
	}
}

func TestCrearProyectoYPlanManual(t *testing.T) {
	app := nuevaAppDePrueba(t)
	mux := nuevoMux(app)

	w := peticionJSON(t, mux, http.MethodPost, "/api/proyecto", map[string]string{
		"nombre": "Agenda de contactos", "descripcion": "Guardar contactos", "lenguaje": "Python",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("crear proyecto: status %d: %s", w.Code, w.Body.String())
	}

	textoPlan := "Crear la estructura: hacer las carpetas iniciales\n" +
		"Leer datos: leer el archivo de contactos\n" +
		"Guardar datos: escribir los contactos en disco\n"
	w = peticionJSON(t, mux, http.MethodPost, "/api/plan/manual", map[string]string{"texto": textoPlan})
	if w.Code != http.StatusOK {
		t.Fatalf("plan manual: status %d: %s", w.Code, w.Body.String())
	}
	var rp planRespuesta
	json.Unmarshal(w.Body.Bytes(), &rp)
	if len(rp.Pasos) != 3 {
		t.Fatalf("se esperaban 3 pasos, obtuve %d: %+v", len(rp.Pasos), rp.Pasos)
	}
	if rp.Pasos[0].Titulo != "Crear la estructura" {
		t.Errorf("título inesperado: %q", rp.Pasos[0].Titulo)
	}

	// El estado ya debe reflejar el proyecto y el plan guardados.
	w = peticionJSON(t, mux, http.MethodGet, "/api/estado", nil)
	var estado estadoRespuesta
	json.Unmarshal(w.Body.Bytes(), &estado)
	if estado.Proyecto == nil || estado.Proyecto.Nombre != "Agenda de contactos" {
		t.Fatalf("proyecto inesperado en /api/estado: %+v", estado.Proyecto)
	}
	if len(estado.Pasos) != 3 {
		t.Fatalf("se esperaban 3 pasos en /api/estado, obtuve %d", len(estado.Pasos))
	}
	if estado.PasoActual != 1 {
		t.Errorf("paso_actual esperado 1, obtuve %d", estado.PasoActual)
	}
}

func TestCompletarPasoAvanzaPasoActual(t *testing.T) {
	app := nuevaAppDePrueba(t)
	mux := nuevoMux(app)

	peticionJSON(t, mux, http.MethodPost, "/api/proyecto", map[string]string{"nombre": "P", "lenguaje": "Python"})
	peticionJSON(t, mux, http.MethodPost, "/api/plan/manual", map[string]string{"texto": "Paso uno\nPaso dos\n"})

	w := peticionJSON(t, mux, http.MethodPost, "/api/paso/1/completar", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("completar paso 1: status %d: %s", w.Code, w.Body.String())
	}
	var r map[string]any
	json.Unmarshal(w.Body.Bytes(), &r)
	if int(r["paso_actual"].(float64)) != 2 {
		t.Fatalf("paso_actual esperado 2, obtuve %v", r["paso_actual"])
	}

	// Completar un paso que no existe debe dar 404.
	w = peticionJSON(t, mux, http.MethodPost, "/api/paso/99/completar", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("se esperaba 404 para paso inexistente, obtuve %d", w.Code)
	}
}

func TestExportarProgreso(t *testing.T) {
	app := nuevaAppDePrueba(t)
	mux := nuevoMux(app)

	peticionJSON(t, mux, http.MethodPost, "/api/proyecto", map[string]string{"nombre": "P", "lenguaje": "Java"})
	peticionJSON(t, mux, http.MethodPost, "/api/plan/manual", map[string]string{"texto": "Paso uno\n"})

	w := peticionJSON(t, mux, http.MethodGet, "/api/exportar", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("exportar: status %d: %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Disposition") == "" {
		t.Error("se esperaba la cabecera Content-Disposition para la descarga")
	}
	var ex exportacion
	if err := json.Unmarshal(w.Body.Bytes(), &ex); err != nil {
		t.Fatalf("exportación no es JSON válido: %v", err)
	}
	if ex.Proyecto == nil || ex.Proyecto.Nombre != "P" {
		t.Fatalf("proyecto exportado inesperado: %+v", ex.Proyecto)
	}
	if len(ex.Pasos) != 1 {
		t.Fatalf("se esperaba 1 paso exportado, obtuve %d", len(ex.Pasos))
	}
}

func TestConfigNuncaExponeClaveReal(t *testing.T) {
	app := nuevaAppDePrueba(t)
	mux := nuevoMux(app)

	w := peticionJSON(t, mux, http.MethodPost, "/api/config", map[string]string{
		"clave_api": "sk-ant-super-secreta-12345", "modelo": "claude-haiku-5-5",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("guardar config: status %d: %s", w.Code, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte("sk-ant-super-secreta-12345")) {
		t.Fatal("¡la respuesta de /api/config expuso la clave real!")
	}

	w = peticionJSON(t, mux, http.MethodGet, "/api/config", nil)
	var cfg configRespuesta
	json.Unmarshal(w.Body.Bytes(), &cfg)
	if !cfg.ClaveConfigurada {
		t.Error("se esperaba clave_configurada=true tras guardar una clave")
	}
	if cfg.Modelo != "claude-haiku-5-5" {
		t.Errorf("modelo esperado claude-haiku-5-5, obtuve %q", cfg.Modelo)
	}
	if bytes.Contains(w.Body.Bytes(), []byte("sk-ant-super-secreta-12345")) {
		t.Fatal("¡la respuesta de GET /api/config expuso la clave real!")
	}
}

func TestProbarConexionUsaMockYNoExponeClave(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(cuerpoRespuesta{Content: []bloqueContenido{{Type: "text", Text: "OK"}}})
	}))
	defer servidor.Close()
	original := urlAPIMensajes
	urlAPIMensajes = servidor.URL
	defer func() { urlAPIMensajes = original }()

	app := nuevaAppDePrueba(t)
	mux := nuevoMux(app)

	w := peticionJSON(t, mux, http.MethodPost, "/api/config/probar", map[string]string{
		"clave_api": "clave-de-prueba-no-real", "modelo": "claude-sonnet-5-5",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("probar conexión: status %d: %s", w.Code, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte("clave-de-prueba-no-real")) {
		t.Fatal("¡la respuesta de /api/config/probar expuso la clave!")
	}
}

func TestTemaClaroOscuro(t *testing.T) {
	app := nuevaAppDePrueba(t)
	mux := nuevoMux(app)

	w := peticionJSON(t, mux, http.MethodPost, "/api/tema", map[string]string{"tema": "oscuro"})
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	w = peticionJSON(t, mux, http.MethodGet, "/api/estado", nil)
	var estado estadoRespuesta
	json.Unmarshal(w.Body.Bytes(), &estado)
	if estado.Tema != "oscuro" {
		t.Errorf("tema esperado oscuro, obtuve %q", estado.Tema)
	}
}

func TestLatidoResponde204(t *testing.T) {
	app := nuevaAppDePrueba(t)
	mux := nuevoMux(app)
	w := peticionJSON(t, mux, http.MethodPost, "/api/latido", nil)
	if w.Code != http.StatusNoContent {
		t.Fatalf("se esperaba 204, obtuve %d", w.Code)
	}
	if app.ultimoLatido.Load() == 0 {
		t.Error("el latido no actualizó ultimoLatido")
	}
}
