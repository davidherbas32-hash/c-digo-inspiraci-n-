// cifrado.go
// -----------
// Ofuscación básica de la clave de API antes de guardarla en SQLite.
//
// Esto NO es cifrado criptográfico fuerte: es un XOR con una clave fija más
// una codificación base64, pensado únicamente para que la clave de API no
// quede guardada como texto plano evidente dentro del archivo .db (por
// ejemplo, si alguien abre el archivo con un editor de texto o hace un
// "strings" sobre él). Quien tenga acceso al propio equipo del usuario y al
// código fuente de este programa siempre podría revertir la ofuscación: la
// única protección real es que la base de datos vive solo en la máquina del
// usuario y nunca se comparte.
package main

import (
	"encoding/base64"
)

// claveOfuscacion es fija y vive en el código fuente: no es un secreto, es
// solo la "llave" del XOR usado para la ofuscación básica descrita arriba.
var claveOfuscacion = []byte("CodigoInspiracion-Anthropic-2026-ofuscacion")

func ofuscar(texto string) string {
	if texto == "" {
		return ""
	}
	datos := []byte(texto)
	salida := make([]byte, len(datos))
	for i, b := range datos {
		salida[i] = b ^ claveOfuscacion[i%len(claveOfuscacion)]
	}
	return base64.StdEncoding.EncodeToString(salida)
}

func desofuscar(texto string) string {
	if texto == "" {
		return ""
	}
	datos, err := base64.StdEncoding.DecodeString(texto)
	if err != nil {
		return ""
	}
	salida := make([]byte, len(datos))
	for i, b := range datos {
		salida[i] = b ^ claveOfuscacion[i%len(claveOfuscacion)]
	}
	return string(salida)
}
