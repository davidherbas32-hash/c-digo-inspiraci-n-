// api_claude.go
// -------------
// Cliente HTTP mínimo para la API de mensajes de Anthropic (Claude), usando
// únicamente net/http de la librería estándar de Go (sin el SDK oficial).
//
// Especificación de la API usada (Messages API):
//
//	POST https://api.anthropic.com/v1/messages
//	Headers:
//	    Content-Type: application/json
//	    x-api-key: <clave del usuario>
//	    anthropic-version: 2026-10-21
//	Body JSON:
//	    {
//	      "model": "<model-id>",
//	      "max_tokens": <int>,
//	      "messages": [{"role": "user", "content": "<texto>"}],
//	      "system": "<opcional>"
//	    }
//
// Respuesta exitosa (HTTP 200): {"content": [{"type": "text", "text": "..."}], ...}
// Respuesta de error (HTTP != 200): {"error": {"type": "...", "message": "..."}}
//
// La clave de API nunca se hardcodea aquí: siempre llega como argumento,
// leída por quien llama desde la base de datos local (ver datos.go).
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// urlAPIMensajes es variable (en vez de una constante) a propósito: así las
// pruebas unitarias pueden apuntarla a un httptest.Server y nunca a la API
// real de Anthropic.
var urlAPIMensajes = "https://api.anthropic.com/v1/messages"

const versionAnthropic = "2026-10-21"

const (
	MaxTokensPruebaConexion = 16
	MaxTokensPlan           = 4096
	MaxTokensPista          = 1024
	MaxTokensRevision       = 1536
)

var clienteHTTP = &http.Client{Timeout: 45 * time.Second}

// Modelo describe una opción de modelo que se muestra en la pantalla de
// Configuración.
type Modelo struct {
	ID          string `json:"id"`
	Etiqueta    string `json:"etiqueta"`
	Descripcion string `json:"descripcion"`
}

// ModelosDisponibles: ids EXACTOS de la API de Anthropic. No inventar ids.
var ModelosDisponibles = []Modelo{
	{ID: "claude-opus-5-5", Etiqueta: "Claude Opus 5.5", Descripcion: "Mejor calidad de razonamiento, el más caro."},
	{ID: "claude-sonnet-5-5", Etiqueta: "Claude Sonnet 5.5 (recomendado)", Descripcion: "Equilibrio entre calidad y costo. Recomendado para esta app."},
	{ID: "claude-haiku-5-5", Etiqueta: "Claude Haiku 5.5", Descripcion: "El más económico y rápido."},
}

func modeloValido(id string) bool {
	for _, m := range ModelosDisponibles {
		if m.ID == id {
			return true
		}
	}
	return false
}

// ErrorClaudeAPI es un error al llamar a la API de Claude. Trae un mensaje
// ya pensado para mostrárselo directamente al usuario (en español, sin
// jerga técnica), además de los datos crudos por si se quieren inspeccionar.
type ErrorClaudeAPI struct {
	MensajeUsuario string
	Status         int
	Tipo           string
	Detalle        string
}

func (e *ErrorClaudeAPI) Error() string { return e.MensajeUsuario }

func nuevoErrorClaude(mensaje string, status int, tipo, detalle string) *ErrorClaudeAPI {
	return &ErrorClaudeAPI{MensajeUsuario: mensaje, Status: status, Tipo: tipo, Detalle: detalle}
}

func mensajeParaStatus(status int, tipo, mensajeAPI string) string {
	switch {
	case status == 401:
		return "La clave de API no es válida (error 401). Revisa que la copiaste completa desde https://console.anthropic.com/ y que no tiene espacios de más."
	case status == 429:
		return "Se alcanzó el límite de uso de la API (error 429). Espera un momento y vuelve a intentarlo, o revisa tu plan en https://console.anthropic.com/"
	case status == 400:
		detalle := ""
		if mensajeAPI != "" {
			detalle = " Detalle: " + mensajeAPI
		}
		return "La petición a la API estaba mal formada (error 400)." + detalle
	case status >= 500:
		return fmt.Sprintf("El servidor de Anthropic tuvo un problema temporal (error %d). Intenta de nuevo en unos segundos.", status)
	case mensajeAPI != "":
		return "Error de la API de Claude: " + mensajeAPI
	default:
		return "Ocurrió un error desconocido al contactar a la API de Claude."
	}
}

// mensajeEntrada es un mensaje del arreglo "messages" del body de la API.
type mensajeEntrada struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type cuerpoPeticion struct {
	Model     string           `json:"model"`
	MaxTokens int              `json:"max_tokens"`
	Messages  []mensajeEntrada `json:"messages"`
	System    string           `json:"system,omitempty"`
}

type bloqueContenido struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type cuerpoRespuesta struct {
	Content []bloqueContenido `json:"content"`
}

type errorAPI struct {
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// llamarAPI hace una llamada a POST /v1/messages y devuelve el texto de la
// primera respuesta de Claude (content[0].text). Devuelve un *ErrorClaudeAPI
// con un mensaje amigable ante cualquier problema (clave inválida, límite de
// uso, petición mal formada, error del servidor, red o JSON).
func llamarAPI(apiKey, model string, mensajes []mensajeEntrada, maxTokens int, system string) (string, error) {
	if strings.TrimSpace(apiKey) == "" {
		return "", nuevoErrorClaude(
			"No hay una clave de API configurada. Ve a Configuración y pega tu clave de Anthropic antes de usar esta función.",
			0, "", "")
	}

	cuerpo := cuerpoPeticion{Model: model, MaxTokens: maxTokens, Messages: mensajes, System: system}
	datos, err := json.Marshal(cuerpo)
	if err != nil {
		return "", nuevoErrorClaude("No se pudo preparar la petición a la API.", 0, "", err.Error())
	}

	peticion, err := http.NewRequest(http.MethodPost, urlAPIMensajes, bytes.NewReader(datos))
	if err != nil {
		return "", nuevoErrorClaude("No se pudo preparar la petición a la API.", 0, "", err.Error())
	}
	peticion.Header.Set("Content-Type", "application/json")
	peticion.Header.Set("x-api-key", apiKey)
	peticion.Header.Set("anthropic-version", versionAnthropic)

	respuesta, err := clienteHTTP.Do(peticion)
	if err != nil {
		return "", nuevoErrorClaude(
			"No se pudo conectar a api.anthropic.com. Revisa tu conexión a internet. Detalle: "+err.Error(),
			0, "", "")
	}
	defer respuesta.Body.Close()

	cuerpoBytes, err := io.ReadAll(io.LimitReader(respuesta.Body, 10<<20))
	if err != nil {
		return "", nuevoErrorClaude("No se pudo leer la respuesta de la API.", respuesta.StatusCode, "", err.Error())
	}

	if respuesta.StatusCode != http.StatusOK {
		var ce errorAPI
		mensajeAPI, tipo := "", ""
		if json.Unmarshal(cuerpoBytes, &ce) == nil {
			mensajeAPI = ce.Error.Message
			tipo = ce.Error.Type
		}
		return "", nuevoErrorClaude(
			mensajeParaStatus(respuesta.StatusCode, tipo, mensajeAPI),
			respuesta.StatusCode, tipo, mensajeAPI)
	}

	var cr cuerpoRespuesta
	if err := json.Unmarshal(cuerpoBytes, &cr); err != nil {
		return "", nuevoErrorClaude("La API respondió con algo que no es JSON válido. Intenta de nuevo.", respuesta.StatusCode, "", err.Error())
	}
	if len(cr.Content) == 0 || cr.Content[0].Text == "" {
		return "", nuevoErrorClaude("La respuesta de Claude no tenía el formato esperado (sin texto).", respuesta.StatusCode, "", "")
	}
	return cr.Content[0].Text, nil
}

// ProbarConexion hace una llamada mínima (max_tokens=16) para verificar que
// la clave funciona.
func ProbarConexion(apiKey, modelo string) (string, error) {
	texto, err := llamarAPI(apiKey, modelo,
		[]mensajeEntrada{{Role: "user", Content: "Responde solo con la palabra OK"}},
		MaxTokensPruebaConexion, "")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(texto), nil
}

// --- extracción de JSON balanceado dentro de texto libre ----------------

// extraerJSONBalanceado busca el primer bloque "{ ... }" balanceado dentro
// de un texto (por si Claude agregó texto extra antes/después del JSON) y lo
// devuelve. Si no encuentra nada balanceado, devuelve el texto completo
// (para que quien llama intente igual decodificarlo y falle con un mensaje
// claro).
func extraerJSONBalanceado(texto string) string {
	runas := []rune(texto)
	inicio := -1
	for i, r := range runas {
		if r == '{' {
			inicio = i
			break
		}
	}
	if inicio == -1 {
		return texto
	}
	profundidad := 0
	dentroDeString := false
	escape := false
	for i := inicio; i < len(runas); i++ {
		ch := runas[i]
		if dentroDeString {
			if escape {
				escape = false
			} else if ch == '\\' {
				escape = true
			} else if ch == '"' {
				dentroDeString = false
			}
			continue
		}
		switch ch {
		case '"':
			dentroDeString = true
		case '{':
			profundidad++
		case '}':
			profundidad--
			if profundidad == 0 {
				return string(runas[inicio : i+1])
			}
		}
	}
	return string(runas[inicio:])
}

func parsearJSONDeRespuesta(texto string, destino any) error {
	if err := json.Unmarshal([]byte(texto), destino); err == nil {
		return nil
	}
	bloque := extraerJSONBalanceado(texto)
	if err := json.Unmarshal([]byte(bloque), destino); err != nil {
		return nuevoErrorClaude(
			"Claude no devolvió un JSON válido para el plan de pasos. Puedes intentar generarlo de nuevo, o pegar el plan manualmente.",
			0, "", err.Error())
	}
	return nil
}

// --- las tres operaciones educativas -------------------------------------

type planGenerado struct {
	Pasos []struct {
		Numero             int    `json:"numero"`
		Titulo             string `json:"titulo"`
		Descripcion        string `json:"descripcion"`
		CriterioCompletado string `json:"criterio_completado"`
	} `json:"pasos"`
}

// GenerarPlanPasos pide a Claude que desglose un proyecto en 5-10 pasos
// pequeños y educativos, en JSON estricto, y devuelve la lista de Paso ya
// renumerada de forma consecutiva.
func GenerarPlanPasos(apiKey, modelo, nombreProyecto, descripcionProyecto, lenguaje string) ([]Paso, error) {
	system := "Eres un tutor de programación paciente y didáctico. Tu tarea es dividir un " +
		"proyecto de programación en pasos pequeños y manejables para alguien que está " +
		"aprendiendo. NUNCA debes escribir el código completo de la solución: solo el " +
		"desglose de pasos. Respondes EXCLUSIVAMENTE con un objeto JSON válido, sin texto " +
		"antes ni después, sin bloques de markdown (nada de ```), con esta forma exacta: " +
		`{"pasos": [{"numero": 1, "titulo": "...", "descripcion": "...", "criterio_completado": "..."}, ...]}`

	descripcion := descripcionProyecto
	if strings.TrimSpace(descripcion) == "" {
		descripcion = "(sin descripción adicional)"
	}
	prompt := fmt.Sprintf(
		"Proyecto: %s\nDescripción: %s\nLenguaje de programación elegido: %s\n\n"+
			"Divide este proyecto en entre 5 y 10 pasos pequeños, concretos y manejables "+
			"para alguien que está APRENDIENDO a programar. Cada paso debe tener: un "+
			"'titulo' corto, una 'descripcion' de qué hacer en ese paso (sin dar la "+
			"solución completa en código, solo guía), y un 'criterio_completado' que "+
			"describa cómo saber que el paso está bien hecho. Responde solo con el JSON "+
			"pedido, nada más.",
		nombreProyecto, descripcion, lenguaje)

	texto, err := llamarAPI(apiKey, modelo,
		[]mensajeEntrada{{Role: "user", Content: prompt}}, MaxTokensPlan, system)
	if err != nil {
		return nil, err
	}

	var plan planGenerado
	if err := parsearJSONDeRespuesta(texto, &plan); err != nil {
		return nil, err
	}
	if len(plan.Pasos) == 0 {
		return nil, nuevoErrorClaude("Claude devolvió un plan vacío. Intenta generarlo de nuevo.", 0, "", "")
	}
	pasos := make([]Paso, 0, len(plan.Pasos))
	for i, item := range plan.Pasos {
		titulo := strings.TrimSpace(item.Titulo)
		if titulo == "" {
			titulo = fmt.Sprintf("Paso %d", i+1)
		}
		pasos = append(pasos, Paso{
			Numero:             i + 1, // renumerado consecutivo, por si Claude no numeró bien
			Titulo:             titulo,
			Descripcion:        strings.TrimSpace(item.Descripcion),
			CriterioCompletado: strings.TrimSpace(item.CriterioCompletado),
		})
	}
	return pasos, nil
}

// PedirPista pide una pista ESCALONADA para el paso actual (no resuelve el
// paso completo). nivelAyuda es cuántas veces el usuario ya pidió ayuda en
// este paso (1 = primera vez => pista conceptual; 2 = segunda vez => más
// detalle; 3+ = pista bastante concreta, pero sin dar el código final).
func PedirPista(apiKey, modelo, nombreProyecto, lenguaje string, paso Paso, notaUsuario string, nivelAyuda int) (string, error) {
	var instruccionNivel string
	switch {
	case nivelAyuda <= 1:
		instruccionNivel = "Esta es la PRIMERA vez que el estudiante pide ayuda en este paso. " +
			"Dale solo una pista CONCEPTUAL: qué idea o concepto debe investigar o recordar, " +
			"sin mencionar funciones o sintaxis exactas."
	case nivelAyuda == 2:
		instruccionNivel = "Esta es la SEGUNDA vez que pide ayuda en este mismo paso. Dale un " +
			"poco más de detalle que la vez anterior: puedes mencionar qué funciones, métodos " +
			"o estructuras generales podrían servir, pero SIN escribir el código de la solución."
	default:
		instruccionNivel = "Esta es al menos la tercera vez que pide ayuda en este mismo paso. " +
			"Dale una pista bastante concreta y específica (puedes incluir un fragmento MÍNIMO " +
			"de código de ejemplo, de una o dos líneas, como ilustración de la idea), pero " +
			"NUNCA le entregues la solución completa del paso."
	}

	system := "Eres un tutor de programación paciente. Tu objetivo es que el estudiante " +
		"aprenda por sí mismo: das pistas que lo guían, nunca la solución completa. " +
		"Responde en español, breve (3-6 líneas), en tono amable y alentador."

	nota := notaUsuario
	if strings.TrimSpace(nota) == "" {
		nota = "(todavía no ha escrito nada)"
	}
	prompt := fmt.Sprintf(
		"Proyecto: %s (lenguaje: %s)\nPaso actual: %s\nDescripción del paso: %s\n"+
			"Criterio para considerarlo completado: %s\n"+
			"Notas / código que el estudiante ya escribió:\n%s\n\n%s\nDa la pista ahora.",
		nombreProyecto, lenguaje, paso.Titulo, paso.Descripcion, paso.CriterioCompletado,
		nota, instruccionNivel)

	return llamarAPI(apiKey, modelo, []mensajeEntrada{{Role: "user", Content: prompt}}, MaxTokensPista, system)
}

// RevisarTrabajo pide a Claude retroalimentación breve sobre el trabajo del
// paso actual.
func RevisarTrabajo(apiKey, modelo, nombreProyecto, lenguaje string, paso Paso, notaUsuario string) (string, error) {
	system := "Eres un tutor de programación que revisa el trabajo de un estudiante en un " +
		"paso específico de un proyecto más grande. Responde en español, en 3-8 líneas. Si " +
		"el trabajo cumple el criterio del paso, dilo claramente y sugiere marcarlo como " +
		"completado. Si falta algo, señala qué revisar con pistas, SIN escribir tú la " +
		"solución completa."

	nota := notaUsuario
	if strings.TrimSpace(nota) == "" {
		nota = "(no escribió nada todavía)"
	}
	prompt := fmt.Sprintf(
		"Proyecto: %s (lenguaje: %s)\nPaso actual: %s\nDescripción del paso: %s\n"+
			"Criterio para considerarlo completado: %s\n\n"+
			"Esto es lo que el estudiante escribió como notas/código para este paso:\n%s\n\n"+
			"Da tu retroalimentación ahora.",
		nombreProyecto, lenguaje, paso.Titulo, paso.Descripcion, paso.CriterioCompletado, nota)

	return llamarAPI(apiKey, modelo, []mensajeEntrada{{Role: "user", Content: prompt}}, MaxTokensRevision, system)
}
