"""
storage.py
----------
Funciones de persistencia en JSON para la app "Codigo Inspiracion -
Estudio de Codigo con IA".

Usa SOLO la libreria estandar de Python (json, pathlib). No requiere
instalar nada con pip. Usa pathlib.Path en todo momento (en vez de
os.path / separadores "/" manuales) para funcionar igual en Windows,
macOS y Linux.

La estructura de datos que se guarda/carga es:

{
    "version": 2,
    "proyecto": {
        "nombre": str,
        "descripcion": str,
        "lenguaje": str
    },
    "pasos": [
        {
            "numero": int,
            "titulo": str,
            "descripcion": str,
            "criterio_completado": str,
            "completado": bool,
            "nota": str,
            "ayuda_solicitada": int   # veces que se pidio una pista en este paso
        },
        ...
    ],
    "paso_actual": int,     # numero de paso en el que esta el usuario
    "tema": "claro" | "oscuro"
}

Nota de compatibilidad: las versiones anteriores de esta app guardaban cada
paso solo con {"numero", "texto", "completado", "nota"}. _migrar_paso()
convierte ese formato antiguo al nuevo sin perder informacion.
"""

import json
from pathlib import Path

NOMBRE_ARCHIVO_DATOS = "estudio_ia_datos.json"


def ruta_datos():
    """Devuelve la ruta absoluta (Path) del archivo de datos, junto al propio script."""
    carpeta = Path(__file__).resolve().parent
    return carpeta / NOMBRE_ARCHIVO_DATOS


def datos_vacios():
    """Estructura inicial vacia (sin proyecto todavia)."""
    return {
        "version": 2,
        "proyecto": {
            "nombre": "",
            "descripcion": "",
            "lenguaje": "Python",
        },
        "pasos": [],
        "paso_actual": 1,
        "tema": "claro",
    }


def _migrar_paso(paso, indice):
    """
    Normaliza un paso (dict) al formato actual, venga de una version
    anterior de la app (solo "texto") o de un plan generado por la IA
    (con "titulo"/"descripcion"/"criterio_completado").
    """
    numero = paso.get("numero", indice)
    titulo = paso.get("titulo")
    if not titulo:
        # Formato antiguo: solo existia "texto".
        titulo = paso.get("texto", f"Paso {indice}")
    return {
        "numero": numero,
        "titulo": str(titulo),
        "descripcion": str(paso.get("descripcion", "") or ""),
        "criterio_completado": str(paso.get("criterio_completado", "") or ""),
        "completado": bool(paso.get("completado", False)),
        "nota": str(paso.get("nota", "") or ""),
        "ayuda_solicitada": int(paso.get("ayuda_solicitada", 0) or 0),
        # Se conserva "texto" por compatibilidad con herramientas externas
        # que puedan leer el JSON directamente (p. ej. ejemplo_datos.json).
        "texto": str(titulo),
    }


def _migrar_datos(datos):
    datos.setdefault("version", 2)
    datos.setdefault("proyecto", {"nombre": "", "descripcion": "", "lenguaje": "Python"})
    datos.setdefault("paso_actual", 1)
    datos.setdefault("tema", "claro")
    pasos = datos.get("pasos") or []
    datos["pasos"] = [_migrar_paso(p, i) for i, p in enumerate(pasos, start=1)]
    return datos


def cargar_datos(ruta=None):
    """
    Carga los datos desde el archivo JSON si existe, migrando el formato
    antiguo de pasos si es necesario.
    Si no existe o esta corrupto, devuelve None (el llamador decide que hacer).
    """
    ruta = Path(ruta) if ruta is not None else ruta_datos()
    if not ruta.is_file():
        return None
    try:
        with ruta.open("r", encoding="utf-8") as f:
            datos = json.load(f)
        # Validacion minima de estructura esperada.
        if not isinstance(datos, dict) or "proyecto" not in datos or "pasos" not in datos:
            return None
        return _migrar_datos(datos)
    except (json.JSONDecodeError, OSError, UnicodeDecodeError):
        return None


def guardar_datos(datos, ruta=None):
    """Guarda la estructura de datos completa como JSON legible (indentado)."""
    ruta = Path(ruta) if ruta is not None else ruta_datos()
    with ruta.open("w", encoding="utf-8") as f:
        json.dump(datos, f, ensure_ascii=False, indent=2)
    return ruta


def exportar_json(datos, ruta_destino):
    """Exporta los datos a una ruta elegida por el usuario (para 'Exportar progreso')."""
    ruta_destino = Path(ruta_destino)
    with ruta_destino.open("w", encoding="utf-8") as f:
        json.dump(datos, f, ensure_ascii=False, indent=2)


def _titulo_paso(paso):
    return paso.get("titulo") or paso.get("texto") or f"Paso {paso.get('numero')}"


def exportar_resumen_txt(datos, ruta_destino):
    """Genera un resumen de texto legible por humanos del progreso actual."""
    ruta_destino = Path(ruta_destino)
    proyecto = datos.get("proyecto", {})
    pasos = datos.get("pasos", [])
    total = len(pasos)
    completados = sum(1 for p in pasos if p.get("completado"))
    porcentaje = int(round((completados / total) * 100)) if total else 0

    lineas = []
    lineas.append("RESUMEN DE PROGRESO - Codigo Inspiracion")
    lineas.append("=" * 55)
    lineas.append(f"Proyecto:    {proyecto.get('nombre', '(sin nombre)')}")
    lineas.append(f"Lenguaje:    {proyecto.get('lenguaje', '')}")
    lineas.append(f"Descripcion: {proyecto.get('descripcion', '')}")
    lineas.append("")
    lineas.append(f"Progreso: {completados} de {total} pasos completados ({porcentaje}%)")
    lineas.append("-" * 55)
    lineas.append("")

    for paso in pasos:
        estado = "[X]" if paso.get("completado") else "[ ]"
        lineas.append(f"{estado} Paso {paso.get('numero')}: {_titulo_paso(paso)}")
        descripcion = (paso.get("descripcion") or "").strip()
        if descripcion:
            lineas.append(f"    Detalle: {descripcion}")
        criterio = (paso.get("criterio_completado") or "").strip()
        if criterio:
            lineas.append(f"    Criterio de completado: {criterio}")
        nota = (paso.get("nota") or "").strip()
        if nota:
            lineas.append(f"    Notas: {nota}")
        lineas.append("")

    contenido = "\n".join(lineas)
    with ruta_destino.open("w", encoding="utf-8") as f:
        f.write(contenido)
    return contenido
