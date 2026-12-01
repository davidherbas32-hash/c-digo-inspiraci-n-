// api_claude_test.go
// ------------------
// Pruebas del cliente de la API de Claude usando httptest.Server: NUNCA se
// llama a la API real de Anthropic ni se usa una clave real. Se simulan
// respuestas de éxito y de error (401, 429, 400, 5xx, JSON malformado).
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// conServidorMock levanta un httptest.Server, apunta urlAPIMensajes hacia él
// mientras corre la prueba, y lo restaura al terminar.
func conServidorMock(t *testing.T, manejador http.HandlerFunc) *httptest.Server {
	t.Helper()
	servidor := httptest.NewServer(manejador)
	original := urlAPIMensajes
	urlAPIMensajes = servidor.URL
	t.Cleanup(func() {
		servidor.Close()
		urlAPIMensajes = original
	})
	return servidor
}

func TestProbarConexionExito(t *testing.T) {
	conServidorMock(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "clave-de-prueba" {
			t.Errorf("x-api-key inesperado: %q", r.Header.Get("x-api-key"))
		}
		if r.Header.Get("anthropic-version") != versionAnthropic {
			t.Errorf("anthropic-version inesperado: %q", r.Header.Get("anthropic-version"))
		}
		var cuerpo cuerpoPeticion
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Fatalf("no se pudo decodificar el body: %v", err)
		}
		if cuerpo.MaxTokens != MaxTokensPruebaConexion {
			t.Errorf("max_tokens esperado %d, obtuve %d", MaxTokensPruebaConexion, cuerpo.MaxTokens)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cuerpoRespuesta{Content: []bloqueContenido{{Type: "text", Text: "OK"}}})
	})

	respuesta, err := ProbarConexion("clave-de-prueba", "claude-sonnet-5-5")
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if respuesta != "OK" {
		t.Errorf("respuesta esperada \"OK\", obtuve %q", respuesta)
	}
}

func TestProbarConexionClaveVacia(t *testing.T) {
	// No se levanta ni se usa ningún servidor: debe fallar antes de hacer
	// cualquier petición de red.
	_, err := ProbarConexion("", "claude-sonnet-5-5")
	if err == nil {
		t.Fatal("se esperaba un error por clave vacía")
	}
}

func TestLlamarAPIError401(t *testing.T) {
	conServidorMock(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]string{"type": "authentication_error", "message": "invalid x-api-key"},
		})
	})

	_, err := ProbarConexion("clave-invalida", "claude-sonnet-5-5")
	if err == nil {
		t.Fatal("se esperaba un error 401")
	}
	ce, ok := err.(*ErrorClaudeAPI)
	if !ok {
		t.Fatalf("se esperaba *ErrorClaudeAPI, obtuve %T", err)
	}
	if ce.Status != http.StatusUnauthorized {
		t.Errorf("status esperado 401, obtuve %d", ce.Status)
	}
	if !strings.Contains(ce.MensajeUsuario, "no es válida") {
		t.Errorf("mensaje de usuario inesperado: %q", ce.MensajeUsuario)
	}
}

func TestLlamarAPIError429(t *testing.T) {
	conServidorMock(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]string{"type": "rate_limit_error", "message": "rate limited"},
		})
	})

	_, err := ProbarConexion("clave", "claude-sonnet-5-5")
	ce, ok := err.(*ErrorClaudeAPI)
	if !ok || ce.Status != http.StatusTooManyRequests {
		t.Fatalf("se esperaba *ErrorClaudeAPI con status 429, obtuve %#v", err)
	}
	if !strings.Contains(ce.MensajeUsuario, "límite de uso") {
		t.Errorf("mensaje de usuario inesperado: %q", ce.MensajeUsuario)
	}
}

func TestLlamarAPIError400(t *testing.T) {
	conServidorMock(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]string{"type": "invalid_request_error", "message": "model not found"},
		})
	})

	_, err := ProbarConexion("clave", "claude-sonnet-5-5")
	ce, ok := err.(*ErrorClaudeAPI)
	if !ok || ce.Status != http.StatusBadRequest {
		t.Fatalf("se esperaba *ErrorClaudeAPI con status 400, obtuve %#v", err)
	}
	if !strings.Contains(ce.MensajeUsuario, "mal formada") {
		t.Errorf("mensaje de usuario inesperado: %q", ce.MensajeUsuario)
	}
}

func TestLlamarAPIError5xx(t *testing.T) {
	conServidorMock(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]string{"type": "api_error", "message": "overloaded"},
		})
	})

	_, err := ProbarConexion("clave", "claude-sonnet-5-5")
	ce, ok := err.(*ErrorClaudeAPI)
	if !ok || ce.Status != http.StatusInternalServerError {
		t.Fatalf("se esperaba *ErrorClaudeAPI con status 500, obtuve %#v", err)
	}
	if !strings.Contains(ce.MensajeUsuario, "problema temporal") {
		t.Errorf("mensaje de usuario inesperado: %q", ce.MensajeUsuario)
	}
}

func TestLlamarAPIJSONMalformado(t *testing.T) {
	conServidorMock(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("esto no es JSON{{{"))
	})

	_, err := ProbarConexion("clave", "claude-sonnet-5-5")
	if err == nil {
		t.Fatal("se esperaba un error por JSON malformado")
	}
}

func TestGenerarPlanPasosExito(t *testing.T) {
	conServidorMock(t, func(w http.ResponseWriter, r *http.Request) {
		textoJSON := `{"pasos": [
			{"numero": 1, "titulo": "Preparar el proyecto", "descripcion": "Crear la carpeta", "criterio_completado": "Existe la carpeta"},
			{"numero": 2, "titulo": "Leer datos", "descripcion": "Leer el archivo de entrada", "criterio_completado": "Se imprime el contenido"}
		]}`
		json.NewEncoder(w).Encode(cuerpoRespuesta{Content: []bloqueContenido{{Type: "text", Text: textoJSON}}})
	})

	pasos, err := GenerarPlanPasos("clave", "claude-sonnet-5-5", "Agenda", "Una agenda de contactos", "Python")
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if len(pasos) != 2 {
		t.Fatalf("se esperaban 2 pasos, obtuve %d", len(pasos))
	}
	if pasos[0].Numero != 1 || pasos[1].Numero != 2 {
		t.Errorf("numeración inesperada: %+v", pasos)
	}
	if pasos[0].Titulo != "Preparar el proyecto" {
		t.Errorf("título inesperado: %q", pasos[0].Titulo)
	}
}

func TestGenerarPlanPasosConTextoExtraAlrededorDelJSON(t *testing.T) {
	conServidorMock(t, func(w http.ResponseWriter, r *http.Request) {
		textoConRuido := "Aquí tienes el plan:\n```json\n" +
			`{"pasos": [{"numero": 1, "titulo": "Paso único", "descripcion": "d", "criterio_completado": "c"}]}` +
			"\n```\nEspero que te sirva."
		json.NewEncoder(w).Encode(cuerpoRespuesta{Content: []bloqueContenido{{Type: "text", Text: textoConRuido}}})
	})

	pasos, err := GenerarPlanPasos("clave", "claude-sonnet-5-5", "Agenda", "", "Python")
	if err != nil {
		t.Fatalf("no se esperaba error con texto extra alrededor del JSON: %v", err)
	}
	if len(pasos) != 1 || pasos[0].Titulo != "Paso único" {
		t.Fatalf("plan inesperado: %+v", pasos)
	}
}

func TestGenerarPlanPasosJSONInvalido(t *testing.T) {
	conServidorMock(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(cuerpoRespuesta{Content: []bloqueContenido{{Type: "text", Text: "no hay json aquí"}}})
	})

	_, err := GenerarPlanPasos("clave", "claude-sonnet-5-5", "Agenda", "", "Python")
	if err == nil {
		t.Fatal("se esperaba un error por JSON inválido")
	}
}

func TestPedirPistaEscalaNivel(t *testing.T) {
	var ultimoPrompt string
	conServidorMock(t, func(w http.ResponseWriter, r *http.Request) {
		var cuerpo cuerpoPeticion
		json.NewDecoder(r.Body).Decode(&cuerpo)
		ultimoPrompt = cuerpo.Messages[0].Content
		json.NewEncoder(w).Encode(cuerpoRespuesta{Content: []bloqueContenido{{Type: "text", Text: "pista"}}})
	})

	paso := Paso{Numero: 1, Titulo: "t", Descripcion: "d", CriterioCompletado: "c"}

	if _, err := PedirPista("clave", "claude-sonnet-5-5", "Proyecto", "Python", paso, "", 1); err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if !strings.Contains(ultimoPrompt, "PRIMERA vez") {
		t.Errorf("se esperaba instrucción de primer nivel, prompt: %q", ultimoPrompt)
	}

	if _, err := PedirPista("clave", "claude-sonnet-5-5", "Proyecto", "Python", paso, "", 3); err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if !strings.Contains(ultimoPrompt, "tercera vez") {
		t.Errorf("se esperaba instrucción de tercer nivel, prompt: %q", ultimoPrompt)
	}
}

func TestExtraerJSONBalanceado(t *testing.T) {
	casos := []struct {
		entrada  string
		esperado string
	}{
		{`{"a": 1}`, `{"a": 1}`},
		{`texto antes {"a": 1} texto después`, `{"a": 1}`},
		{`{"a": {"b": 1}} sobrante`, `{"a": {"b": 1}}`},
		{`{"a": "con } llave dentro de string"}`, `{"a": "con } llave dentro de string"}`},
		{"sin json", "sin json"},
	}
	for _, c := range casos {
		obtenido := extraerJSONBalanceado(c.entrada)
		if obtenido != c.esperado {
			t.Errorf("extraerJSONBalanceado(%q) = %q, esperado %q", c.entrada, obtenido, c.esperado)
		}
	}
}
