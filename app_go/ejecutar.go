// ejecutar.go
// -----------
// Implementa /api/ejecutar: corre un fragmento de código que el usuario
// escribió en el editor de la vista "Progreso", usando el toolchain que YA
// esté instalado en la máquina del usuario (python3/python, node, g++,
// javac/java). Esto corre LOCALMENTE con los permisos del propio usuario —
// es lo mismo que si él lo ejecutara a mano desde su terminal — así que no
// se hace sandboxing adicional, pero sí:
//
//   - el código se escribe a un directorio temporal nuevo por ejecución,
//   - ese directorio se borra siempre al terminar,
//   - la ejecución (y la compilación, si aplica) tiene un límite de tiempo
//     para no colgar el servidor con un bucle infinito del usuario.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

// tiempoLimiteEjecucion es el máximo tiempo que se deja correr (compilar +
// ejecutar) un fragmento de código antes de matarlo.
const tiempoLimiteEjecucion = 9 * time.Second

// resultadoEjecucion es lo que ve el frontend tras ejecutar código.
type resultadoEjecucion struct {
	Stdout        string `json:"stdout"`
	Stderr        string `json:"stderr"`
	CodigoSalida  int    `json:"codigo_salida"`
	TiempoAgotado bool   `json:"tiempo_agotado"`
}

// errorEjecucion es un error ya pensado para mostrarse tal cual al usuario
// (lenguaje no soportado, intérprete/compilador no encontrado en el PATH).
type errorEjecucion struct {
	mensaje string
}

func (e *errorEjecucion) Error() string { return e.mensaje }

// ejecutarCodigo escribe `codigo` a un archivo temporal y lo ejecuta con el
// toolchain correspondiente a `lenguaje`. El directorio temporal creado se
// borra siempre antes de devolver el control, haya ido bien o mal.
func ejecutarCodigo(lenguaje, codigo string) (*resultadoEjecucion, error) {
	dir, err := os.MkdirTemp("", "codigoinspiracion-ejecutar-*")
	if err != nil {
		return nil, fmt.Errorf("no se pudo crear el directorio temporal de ejecución: %w", err)
	}
	defer os.RemoveAll(dir)

	ctx, cancelar := context.WithTimeout(context.Background(), tiempoLimiteEjecucion)
	defer cancelar()

	switch lenguaje {
	case "Python":
		return ejecutarPython(ctx, dir, codigo)
	case "JavaScript":
		return ejecutarJavaScript(ctx, dir, codigo)
	case "C++":
		return ejecutarCPP(ctx, dir, codigo)
	case "Java":
		return ejecutarJava(ctx, dir, codigo)
	default:
		return nil, &errorEjecucion{fmt.Sprintf(
			"La ejecución todavía no está disponible para %q. Por ahora puedes ejecutar código en Python, JavaScript, C++ o Java.",
			lenguaje)}
	}
}

// correr lanza un comando dentro de `dir`, captura su salida y traduce el
// resultado (incluido un posible timeout) a un *resultadoEjecucion.
func correr(ctx context.Context, dir, nombre string, args []string) (*resultadoEjecucion, error) {
	cmd := exec.CommandContext(ctx, nombre, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	resultado := &resultadoEjecucion{Stdout: stdout.String(), Stderr: stderr.String()}

	if ctx.Err() == context.DeadlineExceeded {
		resultado.TiempoAgotado = true
		resultado.CodigoSalida = -1
		if resultado.Stderr != "" {
			resultado.Stderr += "\n"
		}
		resultado.Stderr += fmt.Sprintf(
			"[se agotó el tiempo límite de ejecución (%s) y el proceso fue detenido; revisa si tu código tiene un bucle infinito]",
			tiempoLimiteEjecucion)
		return resultado, nil
	}

	if err != nil {
		var errSalida *exec.ExitError
		if errors.As(err, &errSalida) {
			resultado.CodigoSalida = errSalida.ExitCode()
			return resultado, nil
		}
		// Error al lanzar el proceso (no debería pasar: ya comprobamos que
		// el binario existe con exec.LookPath antes de llegar aquí).
		return nil, fmt.Errorf("no se pudo ejecutar %s: %w", nombre, err)
	}
	resultado.CodigoSalida = 0
	return resultado, nil
}

// --- Python -----------------------------------------------------------

func buscarPython() (string, error) {
	if ruta, err := exec.LookPath("python3"); err == nil {
		return ruta, nil
	}
	if ruta, err := exec.LookPath("python"); err == nil {
		return ruta, nil
	}
	return "", &errorEjecucion{"No se encontró `python3` (ni `python`) en tu PATH. Instala Python desde https://python.org para poder ejecutar código aquí."}
}

func ejecutarPython(ctx context.Context, dir, codigo string) (*resultadoEjecucion, error) {
	bin, err := buscarPython()
	if err != nil {
		return nil, err
	}
	archivo := filepath.Join(dir, "principal.py")
	if err := os.WriteFile(archivo, []byte(codigo), 0o600); err != nil {
		return nil, fmt.Errorf("no se pudo escribir el archivo temporal: %w", err)
	}
	return correr(ctx, dir, bin, []string{archivo})
}

// --- JavaScript (Node.js) ----------------------------------------------

func ejecutarJavaScript(ctx context.Context, dir, codigo string) (*resultadoEjecucion, error) {
	bin, err := exec.LookPath("node")
	if err != nil {
		return nil, &errorEjecucion{"No se encontró `node` en tu PATH. Instala Node.js desde https://nodejs.org para poder ejecutar JavaScript aquí."}
	}
	archivo := filepath.Join(dir, "principal.js")
	if err := os.WriteFile(archivo, []byte(codigo), 0o600); err != nil {
		return nil, fmt.Errorf("no se pudo escribir el archivo temporal: %w", err)
	}
	return correr(ctx, dir, bin, []string{archivo})
}

// --- C++ (g++) ------------------------------------------------------------

func ejecutarCPP(ctx context.Context, dir, codigo string) (*resultadoEjecucion, error) {
	gpp, err := exec.LookPath("g++")
	if err != nil {
		return nil, &errorEjecucion{"No se encontró `g++` en tu PATH. Instala un compilador de C++ (por ejemplo build-essential en Linux, o MinGW-w64 en Windows) para poder ejecutar C++ aquí."}
	}
	fuente := filepath.Join(dir, "principal.cpp")
	if err := os.WriteFile(fuente, []byte(codigo), 0o600); err != nil {
		return nil, fmt.Errorf("no se pudo escribir el archivo temporal: %w", err)
	}
	binario := filepath.Join(dir, "principal_bin")
	if runtime.GOOS == "windows" {
		binario += ".exe"
	}

	compilacion, err := correr(ctx, dir, gpp, []string{fuente, "-o", binario})
	if err != nil {
		return nil, err
	}
	if compilacion.TiempoAgotado || compilacion.CodigoSalida != 0 {
		// Se muestran los errores de compilación como si fueran el
		// resultado de "ejecutar" el código.
		return compilacion, nil
	}

	ejecucion, err := correr(ctx, dir, binario, nil)
	if err != nil {
		return nil, err
	}
	if compilacion.Stderr != "" {
		ejecucion.Stderr = compilacion.Stderr + ejecucion.Stderr
	}
	return ejecucion, nil
}

// --- Java (javac + java) — soporte extra; asume que la clase pública se
// llama Main. -------------------------------------------------------------

func ejecutarJava(ctx context.Context, dir, codigo string) (*resultadoEjecucion, error) {
	javac, err := exec.LookPath("javac")
	if err != nil {
		return nil, &errorEjecucion{"No se encontró `javac` en tu PATH. Instala un JDK (por ejemplo Temurin/Adoptium) para poder ejecutar Java aquí."}
	}
	java, err := exec.LookPath("java")
	if err != nil {
		return nil, &errorEjecucion{"No se encontró `java` en tu PATH. Instala un JDK (por ejemplo Temurin/Adoptium) para poder ejecutar Java aquí."}
	}
	archivo := filepath.Join(dir, "Main.java")
	if err := os.WriteFile(archivo, []byte(codigo), 0o600); err != nil {
		return nil, fmt.Errorf("no se pudo escribir el archivo temporal: %w", err)
	}

	compilacion, err := correr(ctx, dir, javac, []string{archivo})
	if err != nil {
		return nil, err
	}
	if compilacion.TiempoAgotado || compilacion.CodigoSalida != 0 {
		return compilacion, nil
	}

	ejecucion, err := correr(ctx, dir, java, []string{"-cp", dir, "Main"})
	if err != nil {
		return nil, err
	}
	if compilacion.Stderr != "" {
		ejecucion.Stderr = compilacion.Stderr + ejecucion.Stderr
	}
	return ejecucion, nil
}
