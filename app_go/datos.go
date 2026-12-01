// datos.go
// --------
// Esquema de la base de datos SQLite y las funciones CRUD de "Código
// Inspiración". Usa modernc.org/sqlite (implementación de SQLite en Go
// puro, sin cgo), lo mismo que el punto de venta de referencia: así el
// .exe de Windows se puede compilar directamente desde Linux con
// GOOS=windows GOARCH=amd64 go build, sin un compilador C cruzado.
//
// Tablas:
//
//	proyecto -> una sola fila (id=1) con el proyecto activo.
//	pasos    -> los pasos del plan del proyecto activo (numero, titulo,
//	            descripcion, criterio_completado, completado, nota,
//	            ayuda_solicitada).
//	config   -> pares clave/valor: clave de API (ofuscada, ver cifrado.go),
//	            modelo elegido, tema claro/oscuro, paso actual.
package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite"
)

const nombreArchivoDB = "codigoinspiracion.db"

// ClaveModeloRecomendado es el modelo marcado como predeterminado.
const ClaveModeloRecomendado = "claude-sonnet-5-5"

// Paso representa un paso del plan de un proyecto.
type Paso struct {
	Numero             int    `json:"numero"`
	Titulo             string `json:"titulo"`
	Descripcion        string `json:"descripcion"`
	CriterioCompletado string `json:"criterio_completado"`
	Completado         bool   `json:"completado"`
	Nota               string `json:"nota"`
	AyudaSolicitada    int    `json:"ayuda_solicitada"`
}

// Proyecto representa el proyecto activo (uno solo a la vez, igual que la
// versión en Python).
type Proyecto struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	Lenguaje    string `json:"lenguaje"`
}

// LenguajesValidos son las opciones que acepta la pantalla de Proyecto.
var LenguajesValidos = []string{"Python", "C++", "JavaScript", "Java", "C#", "Otro"}

func lenguajeValido(l string) bool {
	for _, v := range LenguajesValidos {
		if v == l {
			return true
		}
	}
	return false
}

// Almacen envuelve la conexión a SQLite y protege el acceso con un mutex:
// modernc.org/sqlite admite una sola conexión de escritura cómoda a la vez
// para una app de escritorio como esta.
type Almacen struct {
	mu sync.Mutex
	db *sql.DB
}

// carpetaDatos devuelve (y crea si falta) la carpeta de datos del usuario,
// multiplataforma:
//   - Windows: %LOCALAPPDATA%\CodigoInspiracion
//   - otros:   ~/.codigo_inspiracion
func carpetaDatos() (string, error) {
	var base string
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		base = filepath.Join(local, "CodigoInspiracion")
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".codigo_inspiracion")
	}
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", err
	}
	return base, nil
}

// rutaBaseDatos devuelve la ruta completa al archivo .db.
func rutaBaseDatos() (string, error) {
	carpeta, err := carpetaDatos()
	if err != nil {
		return "", err
	}
	return filepath.Join(carpeta, nombreArchivoDB), nil
}

// abrirAlmacen abre (o crea) la base de datos SQLite en la ruta dada y
// asegura el esquema.
func abrirAlmacen(ruta string) (*Almacen, error) {
	dsn := "file:" + filepath.ToSlash(ruta) +
		"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	a := &Almacen{db: db}
	if err := a.migrar(); err != nil {
		db.Close()
		return nil, err
	}
	return a, nil
}

func (a *Almacen) migrar() error {
	sentencias := []string{
		`CREATE TABLE IF NOT EXISTS proyecto (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			nombre TEXT NOT NULL DEFAULT '',
			descripcion TEXT NOT NULL DEFAULT '',
			lenguaje TEXT NOT NULL DEFAULT 'Python'
		)`,
		`CREATE TABLE IF NOT EXISTS pasos (
			numero INTEGER PRIMARY KEY,
			titulo TEXT NOT NULL DEFAULT '',
			descripcion TEXT NOT NULL DEFAULT '',
			criterio_completado TEXT NOT NULL DEFAULT '',
			completado INTEGER NOT NULL DEFAULT 0,
			nota TEXT NOT NULL DEFAULT '',
			ayuda_solicitada INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS config (
			clave TEXT PRIMARY KEY,
			valor TEXT NOT NULL DEFAULT ''
		)`,
	}
	for _, s := range sentencias {
		if _, err := a.db.Exec(s); err != nil {
			return fmt.Errorf("migrando esquema: %w", err)
		}
	}
	return nil
}

func (a *Almacen) cerrar() error {
	return a.db.Close()
}

// --- proyecto ---------------------------------------------------------

func (a *Almacen) ObtenerProyecto() (*Proyecto, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := &Proyecto{}
	row := a.db.QueryRow(`SELECT nombre, descripcion, lenguaje FROM proyecto WHERE id = 1`)
	err := row.Scan(&p.Nombre, &p.Descripcion, &p.Lenguaje)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (a *Almacen) GuardarProyecto(p Proyecto) error {
	if !lenguajeValido(p.Lenguaje) {
		p.Lenguaje = "Otro"
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	_, err := a.db.Exec(`
		INSERT INTO proyecto (id, nombre, descripcion, lenguaje) VALUES (1, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET nombre = excluded.nombre,
			descripcion = excluded.descripcion, lenguaje = excluded.lenguaje
	`, p.Nombre, p.Descripcion, p.Lenguaje)
	return err
}

// --- pasos --------------------------------------------------------------

// GuardarPasos reemplaza todo el plan de pasos (lo usan tanto el plan
// generado por IA como el plan pegado manualmente).
func (a *Almacen) GuardarPasos(pasos []Paso) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM pasos`); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO pasos
		(numero, titulo, descripcion, criterio_completado, completado, nota, ayuda_solicitada)
		VALUES (?, ?, ?, ?, 0, '', 0)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, p := range pasos {
		if _, err := stmt.Exec(p.Numero, p.Titulo, p.Descripcion, p.CriterioCompletado); err != nil {
			return err
		}
	}
	if err := a.guardarConfigTx(tx, "paso_actual", "1"); err != nil {
		return err
	}
	return tx.Commit()
}

func (a *Almacen) ObtenerPasos() ([]Paso, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	filas, err := a.db.Query(`SELECT numero, titulo, descripcion, criterio_completado,
		completado, nota, ayuda_solicitada FROM pasos ORDER BY numero ASC`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var pasos []Paso
	for filas.Next() {
		var p Paso
		var completado int
		if err := filas.Scan(&p.Numero, &p.Titulo, &p.Descripcion, &p.CriterioCompletado,
			&completado, &p.Nota, &p.AyudaSolicitada); err != nil {
			return nil, err
		}
		p.Completado = completado != 0
		pasos = append(pasos, p)
	}
	return pasos, filas.Err()
}

func (a *Almacen) ObtenerPaso(numero int) (*Paso, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var p Paso
	var completado int
	row := a.db.QueryRow(`SELECT numero, titulo, descripcion, criterio_completado,
		completado, nota, ayuda_solicitada FROM pasos WHERE numero = ?`, numero)
	err := row.Scan(&p.Numero, &p.Titulo, &p.Descripcion, &p.CriterioCompletado,
		&completado, &p.Nota, &p.AyudaSolicitada)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.Completado = completado != 0
	return &p, nil
}

// IncrementarAyuda sube en 1 el contador ayuda_solicitada de un paso y
// devuelve el nuevo valor (se usa para escalar el nivel de la pista).
func (a *Almacen) IncrementarAyuda(numero int) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, err := a.db.Exec(`UPDATE pasos SET ayuda_solicitada = ayuda_solicitada + 1 WHERE numero = ?`, numero)
	if err != nil {
		return 0, err
	}
	var nuevo int
	err = a.db.QueryRow(`SELECT ayuda_solicitada FROM pasos WHERE numero = ?`, numero).Scan(&nuevo)
	return nuevo, err
}

// GuardarNotaPaso guarda la nota/código que el estudiante escribió para un paso.
func (a *Almacen) GuardarNotaPaso(numero int, nota string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, err := a.db.Exec(`UPDATE pasos SET nota = ? WHERE numero = ?`, nota, numero)
	return err
}

// CompletarPaso marca un paso como completado y, si era el paso actual,
// avanza el paso_actual al siguiente (sin pasarse del último paso + 1).
func (a *Almacen) CompletarPaso(numero int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE pasos SET completado = 1 WHERE numero = ?`, numero); err != nil {
		return err
	}
	actual := 1
	if v, err := a.obtenerConfigTx(tx, "paso_actual"); err == nil && v != "" {
		fmt.Sscanf(v, "%d", &actual)
	}
	if numero >= actual {
		actual = numero + 1
	}
	if err := a.guardarConfigTx(tx, "paso_actual", fmt.Sprintf("%d", actual)); err != nil {
		return err
	}
	return tx.Commit()
}

func (a *Almacen) ObtenerPasoActual() (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	v, err := a.obtenerConfigTx(a.db, "paso_actual")
	if err != nil {
		return 1, err
	}
	if v == "" {
		return 1, nil
	}
	var n int
	if _, err := fmt.Sscanf(v, "%d", &n); err != nil || n < 1 {
		return 1, nil
	}
	return n, nil
}

// --- config: clave de API, modelo, tema --------------------------------

// ejecutor es la interfaz mínima común a *sql.DB y *sql.Tx que usamos para
// leer/escribir la tabla config, tanto dentro como fuera de una transacción.
type ejecutor interface {
	QueryRow(query string, args ...any) *sql.Row
	Exec(query string, args ...any) (sql.Result, error)
}

func (a *Almacen) obtenerConfigTx(e ejecutor, clave string) (string, error) {
	var valor string
	err := e.QueryRow(`SELECT valor FROM config WHERE clave = ?`, clave).Scan(&valor)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return valor, err
}

func (a *Almacen) guardarConfigTx(e ejecutor, clave, valor string) error {
	_, err := e.Exec(`
		INSERT INTO config (clave, valor) VALUES (?, ?)
		ON CONFLICT(clave) DO UPDATE SET valor = excluded.valor
	`, clave, valor)
	return err
}

func (a *Almacen) ObtenerConfigValor(clave string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.obtenerConfigTx(a.db, clave)
}

func (a *Almacen) GuardarConfigValor(clave, valor string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.guardarConfigTx(a.db, clave, valor)
}

// ObtenerClaveAPI devuelve la clave de API YA DESOFUSCADA, en texto plano,
// para uso interno exclusivo del cliente de la API de Claude (api_claude.go).
// Esta función nunca debe exponerse a través de un endpoint JSON.
func (a *Almacen) ObtenerClaveAPI() (string, error) {
	v, err := a.ObtenerConfigValor("clave_api")
	if err != nil {
		return "", err
	}
	return desofuscar(v), nil
}

func (a *Almacen) TieneClaveAPI() (bool, error) {
	clave, err := a.ObtenerClaveAPI()
	if err != nil {
		return false, err
	}
	return clave != "", nil
}

func (a *Almacen) GuardarClaveAPI(clave string) error {
	return a.GuardarConfigValor("clave_api", ofuscar(clave))
}

func (a *Almacen) ObtenerModelo() (string, error) {
	v, err := a.ObtenerConfigValor("modelo")
	if err != nil {
		return "", err
	}
	if v == "" || !modeloValido(v) {
		return ClaveModeloRecomendado, nil
	}
	return v, nil
}

func (a *Almacen) GuardarModelo(modelo string) error {
	if !modeloValido(modelo) {
		modelo = ClaveModeloRecomendado
	}
	return a.GuardarConfigValor("modelo", modelo)
}

func (a *Almacen) ObtenerTema() (string, error) {
	v, err := a.ObtenerConfigValor("tema")
	if err != nil {
		return "", err
	}
	if v != "oscuro" && v != "claro" {
		return "claro", nil
	}
	return v, nil
}

func (a *Almacen) GuardarTema(tema string) error {
	if tema != "oscuro" && tema != "claro" {
		tema = "claro"
	}
	return a.GuardarConfigValor("tema", tema)
}
