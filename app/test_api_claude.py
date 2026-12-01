"""
test_api_claude.py
-------------------
Pruebas unitarias para api_claude.py SIN gastar creditos reales de la API:
usan unittest.mock.patch sobre urllib.request.urlopen para simular
respuestas exitosas y de error (401, 429, 400, JSON malformado).

Ejecutar con:
    python3 -m unittest test_api_claude -v
"""

import io
import json
import unittest
import urllib.error
from unittest.mock import patch, MagicMock

import api_claude


def _respuesta_falsa(cuerpo_dict, status=200):
    """Crea un objeto que simula lo que devuelve urlopen() como context manager."""
    cuerpo_bytes = json.dumps(cuerpo_dict).encode("utf-8")
    mock_resp = MagicMock()
    mock_resp.read.return_value = cuerpo_bytes
    mock_resp.__enter__.return_value = mock_resp
    mock_resp.__exit__.return_value = False
    return mock_resp


def _http_error(status, error_dict):
    cuerpo_bytes = json.dumps({"error": error_dict}).encode("utf-8")
    return urllib.error.HTTPError(
        url="https://api.anthropic.com/v1/messages",
        code=status,
        msg="error",
        hdrs=None,
        fp=io.BytesIO(cuerpo_bytes),
    )


class TestProbarConexion(unittest.TestCase):
    @patch("urllib.request.urlopen")
    def test_conexion_exitosa(self, mock_urlopen):
        mock_urlopen.return_value = _respuesta_falsa(
            {"content": [{"type": "text", "text": "OK"}]}
        )
        resultado = api_claude.probar_conexion("sk-ant-falsa", "claude-sonnet-5-5")
        self.assertEqual(resultado, "OK")

    @patch("urllib.request.urlopen")
    def test_clave_invalida_401(self, mock_urlopen):
        mock_urlopen.side_effect = _http_error(
            401, {"type": "authentication_error", "message": "invalid x-api-key"}
        )
        with self.assertRaises(api_claude.ClaudeAPIError) as ctx:
            api_claude.probar_conexion("clave-mala", "claude-sonnet-5-5")
        self.assertEqual(ctx.exception.status, 401)
        self.assertIn("no es valida", ctx.exception.mensaje_usuario)

    @patch("urllib.request.urlopen")
    def test_limite_de_uso_429(self, mock_urlopen):
        mock_urlopen.side_effect = _http_error(
            429, {"type": "rate_limit_error", "message": "rate limited"}
        )
        with self.assertRaises(api_claude.ClaudeAPIError) as ctx:
            api_claude.probar_conexion("sk-ant-falsa", "claude-sonnet-5-5")
        self.assertEqual(ctx.exception.status, 429)
        self.assertIn("limite de uso", ctx.exception.mensaje_usuario)

    @patch("urllib.request.urlopen")
    def test_peticion_mal_formada_400(self, mock_urlopen):
        mock_urlopen.side_effect = _http_error(
            400, {"type": "invalid_request_error", "message": "model field required"}
        )
        with self.assertRaises(api_claude.ClaudeAPIError) as ctx:
            api_claude.probar_conexion("sk-ant-falsa", "claude-sonnet-5-5")
        self.assertEqual(ctx.exception.status, 400)

    @patch("urllib.request.urlopen")
    def test_error_servidor_5xx_es_reintentable_en_mensaje(self, mock_urlopen):
        mock_urlopen.side_effect = _http_error(500, {"type": "api_error", "message": "oops"})
        with self.assertRaises(api_claude.ClaudeAPIError) as ctx:
            api_claude.probar_conexion("sk-ant-falsa", "claude-sonnet-5-5")
        self.assertEqual(ctx.exception.status, 500)
        self.assertIn("temporal", ctx.exception.mensaje_usuario)

    def test_sin_clave_no_llama_a_la_red(self):
        with self.assertRaises(api_claude.ClaudeAPIError) as ctx:
            api_claude.probar_conexion("", "claude-sonnet-5-5")
        self.assertIn("no hay una clave", ctx.exception.mensaje_usuario.lower())


class TestGenerarPlanPasos(unittest.TestCase):
    @patch("urllib.request.urlopen")
    def test_genera_plan_valido(self, mock_urlopen):
        plan = {
            "pasos": [
                {"numero": 1, "titulo": "Crear el archivo", "descripcion": "Crea main.py",
                 "criterio_completado": "El archivo existe"},
                {"numero": 2, "titulo": "Imprimir saludo", "descripcion": "Usa print()",
                 "criterio_completado": "Se imprime el saludo"},
            ]
        }
        mock_urlopen.return_value = _respuesta_falsa(
            {"content": [{"type": "text", "text": json.dumps(plan)}]}
        )
        pasos = api_claude.generar_plan_pasos(
            "sk-ant-falsa", "claude-sonnet-5-5", "Mi juego", "Un juego simple", "Python"
        )
        self.assertEqual(len(pasos), 2)
        self.assertEqual(pasos[0]["titulo"], "Crear el archivo")
        self.assertEqual(pasos[0]["numero"], 1)
        self.assertEqual(pasos[1]["numero"], 2)

    @patch("urllib.request.urlopen")
    def test_extrae_json_aunque_haya_texto_extra_alrededor(self, mock_urlopen):
        plan = {"pasos": [{"numero": 1, "titulo": "Paso A", "descripcion": "x", "criterio_completado": "y"}]}
        texto_con_ruido = "Aqui esta tu plan:\n" + json.dumps(plan) + "\n¡Buena suerte!"
        mock_urlopen.return_value = _respuesta_falsa(
            {"content": [{"type": "text", "text": texto_con_ruido}]}
        )
        pasos = api_claude.generar_plan_pasos(
            "sk-ant-falsa", "claude-sonnet-5-5", "Mi juego", "desc", "Python"
        )
        self.assertEqual(len(pasos), 1)
        self.assertEqual(pasos[0]["titulo"], "Paso A")

    @patch("urllib.request.urlopen")
    def test_json_malformado_lanza_error_claro(self, mock_urlopen):
        mock_urlopen.return_value = _respuesta_falsa(
            {"content": [{"type": "text", "text": "esto no es json para nada {]"}]}
        )
        with self.assertRaises(api_claude.ClaudeAPIError) as ctx:
            api_claude.generar_plan_pasos(
                "sk-ant-falsa", "claude-sonnet-5-5", "Mi juego", "desc", "Python"
            )
        self.assertIn("JSON", ctx.exception.mensaje_usuario)

    @patch("urllib.request.urlopen")
    def test_json_con_forma_incorrecta_lanza_error_claro(self, mock_urlopen):
        mock_urlopen.return_value = _respuesta_falsa(
            {"content": [{"type": "text", "text": json.dumps({"otracosa": 1})}]}
        )
        with self.assertRaises(api_claude.ClaudeAPIError):
            api_claude.generar_plan_pasos(
                "sk-ant-falsa", "claude-sonnet-5-5", "Mi juego", "desc", "Python"
            )


class TestPedirPistaYRevisar(unittest.TestCase):
    @patch("urllib.request.urlopen")
    def test_pedir_pista_nivel_1(self, mock_urlopen):
        mock_urlopen.return_value = _respuesta_falsa(
            {"content": [{"type": "text", "text": "Piensa en los bucles."}]}
        )
        paso = {"titulo": "Repetir", "descripcion": "usa un bucle", "criterio_completado": "funciona"}
        resultado = api_claude.pedir_pista(
            "sk-ant-falsa", "claude-sonnet-5-5", "Mi juego", "Python", paso, "", 1
        )
        self.assertEqual(resultado, "Piensa en los bucles.")

    @patch("urllib.request.urlopen")
    def test_revisar_trabajo(self, mock_urlopen):
        mock_urlopen.return_value = _respuesta_falsa(
            {"content": [{"type": "text", "text": "Vas muy bien, te falta un detalle."}]}
        )
        paso = {"titulo": "Repetir", "descripcion": "usa un bucle", "criterio_completado": "funciona"}
        resultado = api_claude.revisar_trabajo(
            "sk-ant-falsa", "claude-sonnet-5-5", "Mi juego", "Python", paso, "mi codigo aqui"
        )
        self.assertIn("Vas muy bien", resultado)


class TestExtraerJsonBalanceado(unittest.TestCase):
    def test_bloque_simple(self):
        texto = 'prefijo {"a": 1, "b": {"c": 2}} sufijo'
        bloque = api_claude._extraer_json_balanceado(texto)
        self.assertEqual(json.loads(bloque), {"a": 1, "b": {"c": 2}})

    def test_llaves_dentro_de_string_no_rompen_el_conteo(self):
        texto = '{"a": "texto con } llave suelta", "b": 2}'
        bloque = api_claude._extraer_json_balanceado(texto)
        self.assertEqual(json.loads(bloque), {"a": "texto con } llave suelta", "b": 2})


if __name__ == "__main__":
    unittest.main()
