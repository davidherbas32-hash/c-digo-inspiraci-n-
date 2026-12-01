"""
api_claude.py
-------------
Cliente HTTP minimo para la API de mensajes de Anthropic (Claude), escrito
usando UNICAMENTE la libreria estandar de Python (urllib, json). No usa el
SDK oficial de Anthropic ni la libreria "requests", a proposito: esta app no
tiene ninguna dependencia externa fuera de la libreria estandar.

Especificacion de la API usada (Messages API):

    POST https://api.anthropic.com/v1/messages
    Headers:
        Content-Type: application/json
        x-api-key: <clave del usuario>
        anthropic-version: 2026-10-21
    Body JSON:
        {
          "model": "<model-id>",
          "max_tokens": <int>,
          "messages": [{"role": "user", "content": "<texto>"}],
          "system": "<opcional>"
        }

Respuesta exitosa (HTTP 200): {"content": [{"type": "text", "text": "..."}], ...}
Respuesta de error (HTTP != 200): {"error": {"type": "...", "message": "..."}}

La clave de API nunca se hardcodea aqui: siempre la recibe como argumento,
leida por quien llama desde config.py (que a su vez la lee del archivo de
configuracion local del usuario).
"""

import json
import urllib.error
import urllib.request

API_URL = "https://api.anthropic.com/v1/messages"
ANTHROPIC_VERSION = "2026-10-21"

MAX_TOKENS_PRUEBA_CONEXION = 16
MAX_TOKENS_PLAN = 4096
MAX_TOKENS_PISTA = 1024
MAX_TOKENS_REVISION = 1536

TIMEOUT_SEGUNDOS = 45


class ClaudeAPIError(Exception):
    """
    Error al llamar a la API de Claude. Trae un mensaje ya pensado para
    mostrarsele directamente al usuario (en espanol, sin jerga tecnica),
    ademas de los datos crudos (status HTTP, tipo de error) por si se
    quieren inspeccionar.
    """

    def __init__(self, mensaje_usuario, status=None, tipo=None, detalle=None):
        super().__init__(mensaje_usuario)
        self.mensaje_usuario = mensaje_usuario
        self.status = status
        self.tipo = tipo
        self.detalle = detalle


def _mensaje_para_status(status, tipo, mensaje_api):
    if status == 401:
        return (
            "La clave de API no es valida (error 401). Revisa que la copiaste "
            "completa desde https://console.anthropic.com/ y que no tiene "
            "espacios de mas."
        )
    if status == 429:
        return (
            "Se alcanzo el limite de uso de la API (error 429). Espera un "
            "momento y vuelve a intentarlo, o revisa tu plan en "
            "https://console.anthropic.com/"
        )
    if status == 400:
        detalle = f" Detalle: {mensaje_api}" if mensaje_api else ""
        return f"La peticion a la API estaba mal formada (error 400).{detalle}"
    if status is not None and status >= 500:
        return (
            f"El servidor de Anthropic tuvo un problema temporal (error {status}). "
            "Intenta de nuevo en unos segundos."
        )
    if mensaje_api:
        return f"Error de la API de Claude: {mensaje_api}"
    return "Ocurrio un error desconocido al contactar a la API de Claude."


def _llamar_api(api_key, model, messages, max_tokens, system=None, timeout=TIMEOUT_SEGUNDOS):
    """
    Hace una llamada a POST /v1/messages y devuelve el texto de la primera
    respuesta de Claude (content[0]["text"]). Lanza ClaudeAPIError con un
    mensaje amigable ante cualquier problema (clave invalida, limite de uso,
    peticion mal formada, error del servidor, o problema de red/JSON).
    """
    if not api_key or not api_key.strip():
        raise ClaudeAPIError(
            "No hay una clave de API configurada. Ve a Configuracion y pega "
            "tu clave de Anthropic antes de usar esta funcion."
        )

    cuerpo = {
        "model": model,
        "max_tokens": max_tokens,
        "messages": messages,
    }
    if system:
        cuerpo["system"] = system

    datos = json.dumps(cuerpo).encode("utf-8")
    peticion = urllib.request.Request(
        API_URL,
        data=datos,
        method="POST",
        headers={
            "Content-Type": "application/json",
            "x-api-key": api_key,
            "anthropic-version": ANTHROPIC_VERSION,
        },
    )

    try:
        with urllib.request.urlopen(peticion, timeout=timeout) as respuesta:
            cuerpo_respuesta = respuesta.read().decode("utf-8")
    except urllib.error.HTTPError as e:
        status = e.code
        try:
            cuerpo_error = json.loads(e.read().decode("utf-8"))
            mensaje_api = (cuerpo_error.get("error") or {}).get("message")
            tipo = (cuerpo_error.get("error") or {}).get("type")
        except (json.JSONDecodeError, UnicodeDecodeError, AttributeError):
            mensaje_api = None
            tipo = None
        raise ClaudeAPIError(
            _mensaje_para_status(status, tipo, mensaje_api),
            status=status, tipo=tipo, detalle=mensaje_api,
        ) from e
    except urllib.error.URLError as e:
        raise ClaudeAPIError(
            "No se pudo conectar a api.anthropic.com. Revisa tu conexion a "
            f"internet. Detalle: {getattr(e, 'reason', e)}"
        ) from e

    try:
        datos_respuesta = json.loads(cuerpo_respuesta)
    except json.JSONDecodeError as e:
        raise ClaudeAPIError(
            "La API respondio con algo que no es JSON valido. Intenta de nuevo."
        ) from e

    contenido = datos_respuesta.get("content") or []
    if not contenido or "text" not in contenido[0]:
        raise ClaudeAPIError(
            "La respuesta de Claude no tenia el formato esperado (sin texto)."
        )
    return contenido[0]["text"]


def probar_conexion(api_key, model):
    """
    Llamada minima para verificar que la clave funciona. Devuelve el texto
    de respuesta (idealmente "OK") si todo sale bien, o lanza ClaudeAPIError.
    """
    texto = _llamar_api(
        api_key, model,
        messages=[{"role": "user", "content": "Responde solo con la palabra OK"}],
        max_tokens=MAX_TOKENS_PRUEBA_CONEXION,
    )
    return texto.strip()


def _extraer_json_balanceado(texto):
    """
    Busca el primer bloque '{ ... }' balanceado dentro de un texto (por si
    Claude agrego texto extra antes/despues del JSON) y lo devuelve como
    string. Si no encuentra nada balanceado, devuelve el texto completo
    (para que el llamador intente json.loads igual y falle con un mensaje
    claro).
    """
    inicio = texto.find("{")
    if inicio == -1:
        return texto

    profundidad = 0
    dentro_de_string = False
    escape = False
    for i in range(inicio, len(texto)):
        ch = texto[i]
        if dentro_de_string:
            if escape:
                escape = False
            elif ch == "\\":
                escape = True
            elif ch == '"':
                dentro_de_string = False
            continue
        if ch == '"':
            dentro_de_string = True
        elif ch == "{":
            profundidad += 1
        elif ch == "}":
            profundidad -= 1
            if profundidad == 0:
                return texto[inicio:i + 1]
    return texto[inicio:]


def _parsear_json_de_respuesta(texto):
    """Intenta json.loads directo; si falla, intenta extraer el bloque {...}."""
    try:
        return json.loads(texto)
    except json.JSONDecodeError:
        pass
    bloque = _extraer_json_balanceado(texto)
    try:
        return json.loads(bloque)
    except json.JSONDecodeError as e:
        raise ClaudeAPIError(
            "Claude no devolvio un JSON valido para el plan de pasos. "
            "Puedes intentar generarlo de nuevo, o pegar el plan manualmente."
        ) from e


def generar_plan_pasos(api_key, model, nombre_proyecto, descripcion_proyecto, lenguaje):
    """
    Pide a Claude que desglose un proyecto en 5-10 pasos pequenos y
    educativos, en JSON estricto. Devuelve una lista de dicts:
        [{"numero": 1, "titulo": "...", "descripcion": "...",
          "criterio_completado": "..."}, ...]
    Lanza ClaudeAPIError si la llamada falla o si la respuesta no se puede
    interpretar como un plan valido.
    """
    system = (
        "Eres un tutor de programacion paciente y didactico. Tu tarea es "
        "dividir un proyecto de programacion en pasos pequenos y manejables "
        "para alguien que esta aprendiendo. NUNCA debes escribir el codigo "
        "completo de la solucion: solo el desglose de pasos. Respondes "
        "EXCLUSIVAMENTE con un objeto JSON valido, sin texto antes ni "
        "despues, sin bloques de markdown (nada de ```), con esta forma "
        "exacta: "
        '{"pasos": [{"numero": 1, "titulo": "...", "descripcion": "...", '
        '"criterio_completado": "..."}, ...]}'
    )
    prompt = (
        f"Proyecto: {nombre_proyecto}\n"
        f"Descripcion: {descripcion_proyecto or '(sin descripcion adicional)'}\n"
        f"Lenguaje de programacion elegido: {lenguaje}\n\n"
        "Divide este proyecto en entre 5 y 10 pasos pequenos, concretos y "
        "manejables para alguien que esta APRENDIENDO a programar. Cada paso "
        "debe tener: un 'titulo' corto, una 'descripcion' de que hacer en ese "
        "paso (sin dar la solucion completa en codigo, solo guia), y un "
        "'criterio_completado' que describa como saber que el paso esta bien "
        "hecho. Responde solo con el JSON pedido, nada mas."
    )

    texto = _llamar_api(
        api_key, model,
        messages=[{"role": "user", "content": prompt}],
        max_tokens=MAX_TOKENS_PLAN,
        system=system,
    )

    datos = _parsear_json_de_respuesta(texto)
    if not isinstance(datos, dict) or "pasos" not in datos or not isinstance(datos["pasos"], list):
        raise ClaudeAPIError(
            "Claude devolvio JSON valido pero no tenia la forma esperada "
            '(se esperaba {"pasos": [...]}).'
        )

    pasos = []
    for i, item in enumerate(datos["pasos"], start=1):
        if not isinstance(item, dict):
            continue
        pasos.append({
            "numero": int(item.get("numero") or i),
            "titulo": str(item.get("titulo") or f"Paso {i}").strip(),
            "descripcion": str(item.get("descripcion") or "").strip(),
            "criterio_completado": str(item.get("criterio_completado") or "").strip(),
        })
    if not pasos:
        raise ClaudeAPIError("Claude devolvio un plan vacio. Intenta generarlo de nuevo.")
    # Renumerar de forma consecutiva por si Claude no numero bien.
    for i, paso in enumerate(pasos, start=1):
        paso["numero"] = i
    return pasos


def pedir_pista(api_key, model, nombre_proyecto, lenguaje, paso, nota_usuario, nivel_ayuda):
    """
    Pide una pista ESCALONADA para el paso actual (no resuelve el paso
    completo). 'nivel_ayuda' es cuantas veces el usuario ya pidio ayuda en
    este paso (1 = primera vez => pista conceptual; 2 = segunda vez => mas
    detalle; 3+ = pista bastante concreta, pero sin dar el codigo final).
    """
    if nivel_ayuda <= 1:
        instruccion_nivel = (
            "Esta es la PRIMERA vez que el estudiante pide ayuda en este paso. "
            "Dale solo una pista CONCEPTUAL: que idea o concepto debe investigar "
            "o recordar, sin mencionar funciones o sintaxis exactas."
        )
    elif nivel_ayuda == 2:
        instruccion_nivel = (
            "Esta es la SEGUNDA vez que pide ayuda en este mismo paso. Dale un "
            "poco mas de detalle que la vez anterior: puedes mencionar que "
            "funciones, metodos o estructuras generales podrian servir, pero "
            "SIN escribir el codigo de la solucion."
        )
    else:
        instruccion_nivel = (
            "Esta es al menos la tercera vez que pide ayuda en este mismo paso. "
            "Dale una pista bastante concreta y especifica (puedes incluir un "
            "fragmento MINIMO de codigo de ejemplo, de una o dos lineas, como "
            "ilustracion de la idea), pero NUNCA le entregues la solucion "
            "completa del paso."
        )

    system = (
        "Eres un tutor de programacion paciente. Tu objetivo es que el "
        "estudiante aprenda por si mismo: das pistas que lo guian, nunca "
        "la solucion completa. Responde en espanol, breve (3-6 lineas), "
        "en tono amable y alentador."
    )
    prompt = (
        f"Proyecto: {nombre_proyecto} (lenguaje: {lenguaje})\n"
        f"Paso actual: {paso.get('titulo', '')}\n"
        f"Descripcion del paso: {paso.get('descripcion', '')}\n"
        f"Criterio para considerarlo completado: {paso.get('criterio_completado', '')}\n"
        f"Notas / codigo que el estudiante ya escribio:\n{nota_usuario or '(todavia no ha escrito nada)'}\n\n"
        f"{instruccion_nivel}\n"
        "Da la pista ahora."
    )
    return _llamar_api(
        api_key, model,
        messages=[{"role": "user", "content": prompt}],
        max_tokens=MAX_TOKENS_PISTA,
        system=system,
    )


def revisar_trabajo(api_key, model, nombre_proyecto, lenguaje, paso, nota_usuario):
    """
    Pide a Claude retroalimentacion breve sobre el trabajo del paso actual:
    si esta bien, lo confirma y sugiere marcarlo como completado; si falta
    algo, da pistas de que revisar (sin resolverlo directamente).
    """
    system = (
        "Eres un tutor de programacion que revisa el trabajo de un "
        "estudiante en un paso especifico de un proyecto mas grande. "
        "Responde en espanol, en 3-8 lineas. Si el trabajo cumple el "
        "criterio del paso, dilo claramente y sugiere marcarlo como "
        "completado. Si falta algo, senala que revisar con pistas, SIN "
        "escribir tu la solucion completa."
    )
    prompt = (
        f"Proyecto: {nombre_proyecto} (lenguaje: {lenguaje})\n"
        f"Paso actual: {paso.get('titulo', '')}\n"
        f"Descripcion del paso: {paso.get('descripcion', '')}\n"
        f"Criterio para considerarlo completado: {paso.get('criterio_completado', '')}\n\n"
        f"Esto es lo que el estudiante escribio como notas/codigo para este paso:\n"
        f"{nota_usuario or '(no escribio nada todavia)'}\n\n"
        "Da tu retroalimentacion ahora."
    )
    return _llamar_api(
        api_key, model,
        messages=[{"role": "user", "content": prompt}],
        max_tokens=MAX_TOKENS_REVISION,
        system=system,
    )
