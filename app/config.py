"""
config.py
---------
Configuracion LOCAL de la app "Codigo Inspiracion" (clave de API de Anthropic
y modelo elegido). Es un archivo DISTINTO del archivo de datos del proyecto
(estudio_ia_datos.json): aqui solo vive la configuracion de conexion a la
API, nunca el progreso del usuario.

Usa SOLO la libreria estandar de Python (os, json, pathlib). Funciona igual
en Windows, macOS y Linux:

- En Windows, si existe la variable de entorno APPDATA, la configuracion se
  guarda en "%APPDATA%\\CodigoInspiracion\\estudio_ia_config.json".
- En otros sistemas (Linux/macOS), se guarda en
  "~/.estudio_ia/estudio_ia_config.json".

La clave de API NUNCA se hardcodea en el codigo fuente: el usuario la
escribe una sola vez en la pantalla de Configuracion y queda guardada
localmente en su propia maquina. La app nunca envia esa clave a ningun
destino que no sea "api.anthropic.com".
"""

import json
import os
from pathlib import Path

NOMBRE_ARCHIVO_CONFIG = "estudio_ia_config.json"

# Modelos disponibles (ids exactos de la API de Anthropic). No inventar ids.
MODELOS_DISPONIBLES = [
    {
        "id": "claude-opus-5-5",
        "etiqueta": "Claude Opus 5.5",
        "descripcion": "Mejor calidad de razonamiento, el mas caro.",
    },
    {
        "id": "claude-sonnet-5-5",
        "etiqueta": "Claude Sonnet 5.5 (recomendado)",
        "descripcion": "Equilibrio entre calidad y costo. Recomendado para esta app.",
    },
    {
        "id": "claude-haiku-5-5",
        "etiqueta": "Claude Haiku 5.5",
        "descripcion": "El mas economico y rapido.",
    },
]

MODELO_RECOMENDADO = "claude-sonnet-5-5"
IDS_MODELOS_VALIDOS = [m["id"] for m in MODELOS_DISPONIBLES]


def carpeta_config():
    """
    Devuelve (y crea si no existe) la carpeta de configuracion del usuario,
    multiplataforma, usando pathlib.Path en todo momento.
    """
    appdata = os.environ.get("APPDATA")
    if appdata:
        base = Path(appdata) / "CodigoInspiracion"
    else:
        base = Path.home() / ".estudio_ia"
    base.mkdir(parents=True, exist_ok=True)
    return base


def ruta_config():
    """Ruta absoluta (Path) al archivo de configuracion local."""
    return carpeta_config() / NOMBRE_ARCHIVO_CONFIG


def config_vacia():
    return {
        "api_key": "",
        "modelo": MODELO_RECOMENDADO,
    }


def cargar_config():
    """
    Carga la configuracion local desde disco. Si no existe o esta corrupta,
    devuelve una configuracion vacia (nunca lanza una excepcion hacia la UI).
    """
    ruta = ruta_config()
    if not ruta.is_file():
        return config_vacia()
    try:
        with ruta.open("r", encoding="utf-8") as f:
            datos = json.load(f)
        if not isinstance(datos, dict):
            return config_vacia()
        config = config_vacia()
        config["api_key"] = datos.get("api_key", "") or ""
        modelo = datos.get("modelo") or MODELO_RECOMENDADO
        config["modelo"] = modelo if modelo in IDS_MODELOS_VALIDOS else MODELO_RECOMENDADO
        return config
    except (json.JSONDecodeError, OSError, UnicodeDecodeError):
        return config_vacia()


def guardar_config(config):
    """Guarda la configuracion local (clave de API + modelo elegido) en disco."""
    ruta = ruta_config()
    a_guardar = {
        "api_key": config.get("api_key", "") or "",
        "modelo": config.get("modelo") or MODELO_RECOMENDADO,
    }
    with ruta.open("w", encoding="utf-8") as f:
        json.dump(a_guardar, f, ensure_ascii=False, indent=2)
    return ruta


def hay_clave_configurada(config=None):
    config = config if config is not None else cargar_config()
    return bool((config.get("api_key") or "").strip())
