// handlers.go
// -----------
// Manejadores HTTP de la API JSON ("/api/..."). Todas las respuestas son
// JSON; la clave de API real NUNCA se incluye en ninguna respuesta.
package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
)

// servidorApp agrupa el estado que necesitan los manejadores HTTP.
type servidorApp struct {
	alm          *Almacen
	ultimoLatido atomic.Int64
}

func escribirJSON(w http.ResponseWriter, status int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(cuerpo)
}

func escribirError(w http.ResponseWriter, status int, mensaje string) {
	escribirJSON(w, status, map[string]string{"error": mensaje})
}

// errorClaudeComoHTTP traduce un error (idealmente *ErrorClaudeAPI) a una
// respuesta HTTP con el mensaje ya pensado para el usuario.
func errorClaudeComoHTTP(w http.ResponseWriter, err error) {
	if ce, ok := err.(*ErrorClaudeAPI); ok {
		status := ce.Status
		if status < 400 || status > 599 {
			status = http.StatusBadGateway
		}
		escribirError(w, status, ce.MensajeUsuario)
		return
	}
	escribirError(w, http.StatusInternalServerError, err.Error())
}

func leerJSON(r *http.Request, destino any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(destino)
}

// --- /api/estado ----------------------------------------------------------

type estadoRespuesta struct {
	Proyecto         *Proyecto `json:"proyecto"`
	Pasos            []Paso    `json:"pasos"`
	PasoActual       int       `json:"paso_actual"`
	Tema             string    `json:"tema"`
	ClaveConfigurada bool      `json:"clave_configurada"`
	Modelo           string    `json:"modelo"`
	Lenguajes        []string  `json:"lenguajes_validos"`
}

func (s *servidorApp) manejarEstado(w http.ResponseWriter, r *http.Request) {
	proyecto, err := s.alm.ObtenerProyecto()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	pasos, err := s.alm.ObtenerPasos()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	pasoActual, err := s.alm.ObtenerPasoActual()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	tema, err := s.alm.ObtenerTema()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	claveOK, err := s.alm.TieneClaveAPI()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	modelo, err := s.alm.ObtenerModelo()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, estadoRespuesta{
		Proyecto: proyecto, Pasos: pasos, PasoActual: pasoActual, Tema: tema,
		ClaveConfigurada: claveOK, Modelo: modelo, Lenguajes: LenguajesValidos,
	})
}

// --- /api/proyecto ----------------------------------------------------------

func (s *servidorApp) manejarProyecto(w http.ResponseWriter, r *http.Request) {
	var p Proyecto
	if err := leerJSON(r, &p); err != nil {
		escribirError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}
	p.Nombre = strings.TrimSpace(p.Nombre)
	if p.Nombre == "" {
		escribirError(w, http.StatusBadRequest, "El proyecto necesita un nombre.")
		return
	}
	if !lenguajeValido(p.Lenguaje) {
		p.Lenguaje = "Otro"
	}
	if err := s.alm.GuardarProyecto(p); err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, p)
}

// --- /api/plan/generar y /api/plan/manual ---------------------------------

type planRespuesta struct {
	Pasos []Paso `json:"pasos"`
}

func (s *servidorApp) manejarPlanGenerar(w http.ResponseWriter, r *http.Request) {
	proyecto, err := s.alm.ObtenerProyecto()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if proyecto == nil || strings.TrimSpace(proyecto.Nombre) == "" {
		escribirError(w, http.StatusBadRequest, "Primero describe tu proyecto en la sección Proyecto.")
		return
	}
	apiKey, err := s.alm.ObtenerClaveAPI()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	modelo, err := s.alm.ObtenerModelo()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	pasos, err := GenerarPlanPasos(apiKey, modelo, proyecto.Nombre, proyecto.Descripcion, proyecto.Lenguaje)
	if err != nil {
		errorClaudeComoHTTP(w, err)
		return
	}
	if err := s.alm.GuardarPasos(pasos); err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, planRespuesta{Pasos: pasos})
}

type planManualPeticion struct {
	Texto string `json:"texto"`
}

// manejarPlanManual recibe un plan pegado a mano: una línea = un paso. Las
// líneas vacías se ignoran; si una línea trae "Título: descripción" o
// "Título - descripción", se separan en título/descripción.
func (s *servidorApp) manejarPlanManual(w http.ResponseWriter, r *http.Request) {
	var peticion planManualPeticion
	if err := leerJSON(r, &peticion); err != nil {
		escribirError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}
	var pasos []Paso
	numero := 0
	for _, linea := range strings.Split(peticion.Texto, "\n") {
		linea = strings.TrimSpace(linea)
		linea = strings.TrimLeft(linea, "-*•0123456789. ")
		if linea == "" {
			continue
		}
		numero++
		titulo, descripcion := linea, ""
		for _, sep := range []string{": ", " - ", " — "} {
			if i := strings.Index(linea, sep); i > 0 {
				titulo, descripcion = linea[:i], linea[i+len(sep):]
				break
			}
		}
		pasos = append(pasos, Paso{Numero: numero, Titulo: titulo, Descripcion: descripcion})
	}
	if len(pasos) == 0 {
		escribirError(w, http.StatusBadRequest, "No se encontró ningún paso en el texto pegado (una línea = un paso).")
		return
	}
	if err := s.alm.GuardarPasos(pasos); err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, planRespuesta{Pasos: pasos})
}

// --- /api/paso/{numero}/... --------------------------------------------

func numeroDePaso(r *http.Request) (int, bool) {
	n, err := strconv.Atoi(r.PathValue("numero"))
	if err != nil || n < 1 {
		return 0, false
	}
	return n, true
}

type pistaPeticion struct {
	Nota string `json:"nota"`
}

type pistaRespuesta struct {
	Pista           string `json:"pista"`
	AyudaSolicitada int    `json:"ayuda_solicitada"`
}

func (s *servidorApp) manejarPedirPista(w http.ResponseWriter, r *http.Request) {
	numero, ok := numeroDePaso(r)
	if !ok {
		escribirError(w, http.StatusBadRequest, "Número de paso inválido.")
		return
	}
	var peticion pistaPeticion
	_ = leerJSON(r, &peticion) // el body es opcional

	paso, err := s.alm.ObtenerPaso(numero)
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if paso == nil {
		escribirError(w, http.StatusNotFound, "Ese paso no existe.")
		return
	}
	proyecto, err := s.alm.ObtenerProyecto()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	apiKey, err := s.alm.ObtenerClaveAPI()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	modelo, err := s.alm.ObtenerModelo()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	nivel, err := s.alm.IncrementarAyuda(numero)
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	nombre, lenguaje := "", "Python"
	if proyecto != nil {
		nombre, lenguaje = proyecto.Nombre, proyecto.Lenguaje
	}
	pista, err := PedirPista(apiKey, modelo, nombre, lenguaje, *paso, peticion.Nota, nivel)
	if err != nil {
		errorClaudeComoHTTP(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, pistaRespuesta{Pista: pista, AyudaSolicitada: nivel})
}

type revisarPeticion struct {
	Nota string `json:"nota"`
}

type revisarRespuesta struct {
	Retroalimentacion string `json:"retroalimentacion"`
}

func (s *servidorApp) manejarRevisarTrabajo(w http.ResponseWriter, r *http.Request) {
	numero, ok := numeroDePaso(r)
	if !ok {
		escribirError(w, http.StatusBadRequest, "Número de paso inválido.")
		return
	}
	var peticion revisarPeticion
	if err := leerJSON(r, &peticion); err != nil {
		escribirError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}
	if err := s.alm.GuardarNotaPaso(numero, peticion.Nota); err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	paso, err := s.alm.ObtenerPaso(numero)
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if paso == nil {
		escribirError(w, http.StatusNotFound, "Ese paso no existe.")
		return
	}
	proyecto, err := s.alm.ObtenerProyecto()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	apiKey, err := s.alm.ObtenerClaveAPI()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	modelo, err := s.alm.ObtenerModelo()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	nombre, lenguaje := "", "Python"
	if proyecto != nil {
		nombre, lenguaje = proyecto.Nombre, proyecto.Lenguaje
	}
	retro, err := RevisarTrabajo(apiKey, modelo, nombre, lenguaje, *paso, peticion.Nota)
	if err != nil {
		errorClaudeComoHTTP(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, revisarRespuesta{Retroalimentacion: retro})
}

func (s *servidorApp) manejarCompletarPaso(w http.ResponseWriter, r *http.Request) {
	numero, ok := numeroDePaso(r)
	if !ok {
		escribirError(w, http.StatusBadRequest, "Número de paso inválido.")
		return
	}
	paso, err := s.alm.ObtenerPaso(numero)
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if paso == nil {
		escribirError(w, http.StatusNotFound, "Ese paso no existe.")
		return
	}
	if err := s.alm.CompletarPaso(numero); err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	pasoActual, err := s.alm.ObtenerPasoActual()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"ok": true, "paso_actual": pasoActual})
}

// --- /api/config ------------------------------------------------------

type configRespuesta struct {
	Modelo             string   `json:"modelo"`
	ClaveConfigurada   bool     `json:"clave_configurada"`
	ModelosDisponibles []Modelo `json:"modelos_disponibles"`
}

func (s *servidorApp) manejarObtenerConfig(w http.ResponseWriter, r *http.Request) {
	modelo, err := s.alm.ObtenerModelo()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	claveOK, err := s.alm.TieneClaveAPI()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, configRespuesta{Modelo: modelo, ClaveConfigurada: claveOK, ModelosDisponibles: ModelosDisponibles})
}

type configPeticion struct {
	ClaveAPI string `json:"clave_api"`
	Modelo   string `json:"modelo"`
}

func (s *servidorApp) manejarGuardarConfig(w http.ResponseWriter, r *http.Request) {
	var peticion configPeticion
	if err := leerJSON(r, &peticion); err != nil {
		escribirError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}
	// Una clave vacía en la petición significa "no cambiar la clave ya
	// guardada" (así el frontend no necesita reenviar la clave real cada
	// vez que solo cambia el modelo).
	if strings.TrimSpace(peticion.ClaveAPI) != "" {
		if err := s.alm.GuardarClaveAPI(strings.TrimSpace(peticion.ClaveAPI)); err != nil {
			escribirError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if peticion.Modelo != "" {
		if err := s.alm.GuardarModelo(peticion.Modelo); err != nil {
			escribirError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	s.manejarObtenerConfig(w, r)
}

type probarConexionRespuesta struct {
	OK        bool   `json:"ok"`
	Respuesta string `json:"respuesta,omitempty"`
}

func (s *servidorApp) manejarProbarConexion(w http.ResponseWriter, r *http.Request) {
	apiKey, err := s.alm.ObtenerClaveAPI()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	modelo, err := s.alm.ObtenerModelo()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// También se acepta una clave nueva directamente en el body (sin
	// guardarla), para probar antes de confirmar el guardado.
	var peticion configPeticion
	if err := leerJSON(r, &peticion); err == nil && strings.TrimSpace(peticion.ClaveAPI) != "" {
		apiKey = strings.TrimSpace(peticion.ClaveAPI)
	}
	if peticion.Modelo != "" && modeloValido(peticion.Modelo) {
		modelo = peticion.Modelo
	}
	respuesta, err := ProbarConexion(apiKey, modelo)
	if err != nil {
		errorClaudeComoHTTP(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, probarConexionRespuesta{OK: true, Respuesta: respuesta})
}

// --- /api/tema ----------------------------------------------------------

type temaPeticion struct {
	Tema string `json:"tema"`
}

func (s *servidorApp) manejarTema(w http.ResponseWriter, r *http.Request) {
	var peticion temaPeticion
	if err := leerJSON(r, &peticion); err != nil {
		escribirError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}
	if err := s.alm.GuardarTema(peticion.Tema); err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	tema, _ := s.alm.ObtenerTema()
	escribirJSON(w, http.StatusOK, map[string]string{"tema": tema})
}

// --- /api/latido ----------------------------------------------------------

func (s *servidorApp) manejarLatido(w http.ResponseWriter, r *http.Request) {
	s.ultimoLatido.Store(nowUnix())
	w.WriteHeader(http.StatusNoContent)
}

// --- /api/exportar ----------------------------------------------------------

type exportacion struct {
	Proyecto   *Proyecto `json:"proyecto"`
	Pasos      []Paso    `json:"pasos"`
	PasoActual int       `json:"paso_actual"`
	Tema       string    `json:"tema"`
}

func (s *servidorApp) manejarExportar(w http.ResponseWriter, r *http.Request) {
	proyecto, err := s.alm.ObtenerProyecto()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	pasos, err := s.alm.ObtenerPasos()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	pasoActual, err := s.alm.ObtenerPasoActual()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	tema, err := s.alm.ObtenerTema()
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="codigo_inspiracion_progreso.json"`)
	escribirJSON(w, http.StatusOK, exportacion{Proyecto: proyecto, Pasos: pasos, PasoActual: pasoActual, Tema: tema})
}

// --- /api/ejecutar ----------------------------------------------------

type ejecutarPeticion struct {
	Lenguaje string `json:"lenguaje"`
	Codigo   string `json:"codigo"`
}

func (s *servidorApp) manejarEjecutar(w http.ResponseWriter, r *http.Request) {
	var peticion ejecutarPeticion
	if err := leerJSON(r, &peticion); err != nil {
		escribirError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}
	lenguaje := strings.TrimSpace(peticion.Lenguaje)
	if lenguaje == "" {
		escribirError(w, http.StatusBadRequest, "Falta indicar el lenguaje del código a ejecutar.")
		return
	}
	if strings.TrimSpace(peticion.Codigo) == "" {
		escribirError(w, http.StatusBadRequest, "No hay código para ejecutar.")
		return
	}

	resultado, err := ejecutarCodigo(lenguaje, peticion.Codigo)
	if err != nil {
		var ee *errorEjecucion
		if errors.As(err, &ee) {
			escribirError(w, http.StatusBadRequest, ee.Error())
			return
		}
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, resultado)
}

// registrarRutas conecta todos los endpoints "/api/..." al mux.
func (s *servidorApp) registrarRutas(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/estado", s.manejarEstado)
	mux.HandleFunc("POST /api/proyecto", s.manejarProyecto)
	mux.HandleFunc("POST /api/plan/generar", s.manejarPlanGenerar)
	mux.HandleFunc("POST /api/plan/manual", s.manejarPlanManual)
	mux.HandleFunc("POST /api/paso/{numero}/pista", s.manejarPedirPista)
	mux.HandleFunc("POST /api/paso/{numero}/revisar", s.manejarRevisarTrabajo)
	mux.HandleFunc("POST /api/paso/{numero}/completar", s.manejarCompletarPaso)
	mux.HandleFunc("GET /api/config", s.manejarObtenerConfig)
	mux.HandleFunc("POST /api/config", s.manejarGuardarConfig)
	mux.HandleFunc("POST /api/config/probar", s.manejarProbarConexion)
	mux.HandleFunc("POST /api/tema", s.manejarTema)
	mux.HandleFunc("POST /api/latido", s.manejarLatido)
	mux.HandleFunc("GET /api/exportar", s.manejarExportar)
	mux.HandleFunc("POST /api/ejecutar", s.manejarEjecutar)
}
