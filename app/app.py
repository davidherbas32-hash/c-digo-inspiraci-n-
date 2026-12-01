"""
app.py
------
Interfaz grafica (tkinter) de "Codigo Inspiracion - Estudio de Codigo con IA".

Escrita 100% en Python estandar (tkinter + ttk + threading + urllib, a
traves de api_claude.py). No requiere pip install. Todo el estado del
proyecto se guarda/carga en JSON a traves de storage.py; la configuracion
de la API (clave + modelo) se guarda por separado a traves de config.py.

Diseno "tipo punto de venta": barra lateral fija de navegacion, panel
superior tipo "ticket de caja" con el estado del proyecto en vivo, tarjetas
grandes y coloridas para los pasos, botones grandes con efecto hover/click,
y transiciones animadas entre secciones.
"""

import threading
import tkinter as tk
import tkinter.font as tkfont
from pathlib import Path
from tkinter import ttk, messagebox, filedialog

import api_claude
import config as config_mod
import storage

LENGUAJES = ["Python", "C++", "JavaScript", "Java", "C#", "Otro"]
LENGUAJE_RECOMENDADO = "Python"

NOMBRE_APP = "Codigo Inspiracion"
TITULO_VENTANA = "Código Inspiración — Estudio de Código con IA"

TEXTO_ACERCA_DE = (
    "Código Inspiración — un proyecto educativo que usa la API de Claude "
    "(Anthropic) para enseñar a programar paso a paso. Hecho como una "
    "pequeña inversión a largo plazo en aprender con IA."
)

AYUDA_TEXTO = (
    "Como funciona esta app:\n\n"
    "1. En 'Proyecto' describes que quieres construir y eliges el lenguaje "
    "(Python, C++, JavaScript, Java, C#, u otro).\n"
    "2. En 'Plan de pasos' generas un desglose con la IA de Claude (si ya "
    "configuraste tu clave en 'Configuracion'), o pegas un plan que te haya "
    "dado Claude en otra conversacion.\n"
    "3. En 'Progreso' trabajas un paso a la vez: escribes tus notas/codigo, "
    "puedes pedir una pista o pedirle a Claude que revise tu trabajo, y "
    "marcas el paso como completado antes de avanzar al siguiente.\n"
    "4. Tu progreso se guarda automaticamente en esta misma carpeta."
)

SECCIONES = [
    ("inicio", "🏠", "Proyecto"),
    ("plan", "📝", "Plan de pasos"),
    ("progreso", "🚀", "Progreso"),
    ("configuracion", "⚙️", "Configuración"),
    ("acerca", "ℹ️", "Acerca de"),
]

TEMAS = {
    "claro": {
        "bg": "#f5f6fa",
        "bg_card": "#ffffff",
        "fg": "#1e1e2f",
        "fg_suave": "#5b5f73",
        "accent": "#4a6cf7",
        "accent_hover": "#3955d8",
        "accent_light": "#dbe4ff",
        "success": "#2ecc71",
        "success_hover": "#27ae60",
        "border": "#d8dbe6",
        "sidebar_bg": "#1e1e2f",
        "sidebar_fg": "#e9eaf5",
        "sidebar_fg_suave": "#9ea1c4",
        "sidebar_activo": "#4a6cf7",
        "pill_locked": "#c9ccd6",
        "pill_locked_fg": "#6b6f80",
        "pill_done": "#2ecc71",
        "pill_current": "#4a6cf7",
        "entry_bg": "#ffffff",
        "danger": "#e74c3c",
        "danger_hover": "#c0392b",
        "ticket_bg": "#101124",
        "ticket_fg": "#ffffff",
        "ticket_fg_suave": "#b7baf0",
        "card_morado": "#7c5cff",
        "card_morado_hover": "#6a48ef",
        "card_naranja": "#ff8a3d",
        "card_naranja_hover": "#f07324",
        "card_verde": "#2ecc71",
        "card_verde_hover": "#27ae60",
        "card_azul": "#2aa9ff",
        "card_azul_hover": "#1a8fe0",
    },
    "oscuro": {
        "bg": "#14151f",
        "bg_card": "#20212f",
        "fg": "#f1f1f6",
        "fg_suave": "#a9acc0",
        "accent": "#6c8cff",
        "accent_hover": "#8aa3ff",
        "accent_light": "#2c2f52",
        "success": "#2ecc71",
        "success_hover": "#58d68d",
        "border": "#33364a",
        "sidebar_bg": "#0c0d16",
        "sidebar_fg": "#e9eaf5",
        "sidebar_fg_suave": "#8689ab",
        "sidebar_activo": "#6c8cff",
        "pill_locked": "#3c3e52",
        "pill_locked_fg": "#8b8ea3",
        "pill_done": "#2ecc71",
        "pill_current": "#6c8cff",
        "entry_bg": "#2a2c3d",
        "danger": "#e74c3c",
        "danger_hover": "#ff6b5b",
        "ticket_bg": "#06070d",
        "ticket_fg": "#ffffff",
        "ticket_fg_suave": "#9b9ed6",
        "card_morado": "#8a6cff",
        "card_morado_hover": "#9c82ff",
        "card_naranja": "#ff9a56",
        "card_naranja_hover": "#ffab73",
        "card_verde": "#2ecc71",
        "card_verde_hover": "#58d68d",
        "card_azul": "#3bb6ff",
        "card_azul_hover": "#60c6ff",
    },
}


def interpolar_color(color_inicio, color_fin, t):
    """Interpola linealmente entre dos colores hex (#rrggbb) con t en [0,1]."""
    t = max(0.0, min(1.0, t))

    def hex_a_rgb(c):
        c = c.lstrip("#")
        return tuple(int(c[i:i + 2], 16) for i in (0, 2, 4))

    r1, g1, b1 = hex_a_rgb(color_inicio)
    r2, g2, b2 = hex_a_rgb(color_fin)
    r = int(r1 + (r2 - r1) * t)
    g = int(g1 + (g2 - g1) * t)
    b = int(b1 + (b2 - b1) * t)
    return f"#{r:02x}{g:02x}{b:02x}"


def fuente_familia_disponible():
    """
    Elige una familia de fuente con buen soporte multiplataforma: intenta
    "Segoe UI" (nativa de Windows) y cae a "Helvetica" (o la fuente por
    defecto de Tk) si no esta disponible, por ejemplo en Linux/macOS.
    """
    try:
        familias = set(tkfont.families())
    except tk.TclError:
        return "TkDefaultFont"
    if "Segoe UI" in familias:
        return "Segoe UI"
    if "Helvetica" in familias:
        return "Helvetica"
    return "TkDefaultFont"


class BotonDinamico(tk.Button):
    """Boton grande con efecto hover y efecto de click (estilo punto de venta)."""

    def __init__(self, master, texto, comando, color_normal, color_hover, color_texto="white",
                 font_familia="Segoe UI", font_tam=10, **kwargs):
        super().__init__(
            master,
            text=texto,
            command=comando,
            bg=color_normal,
            fg=color_texto,
            activebackground=color_hover,
            activeforeground=color_texto,
            relief="flat",
            bd=0,
            padx=16,
            pady=10,
            cursor="hand2",
            font=(font_familia, font_tam, "bold"),
            **kwargs,
        )
        self._color_normal = color_normal
        self._color_hover = color_hover
        self.bind("<Enter>", self._al_entrar)
        self.bind("<Leave>", self._al_salir)
        self.bind("<ButtonPress-1>", self._al_presionar)
        self.bind("<ButtonRelease-1>", self._al_soltar)

    def _al_entrar(self, _evento):
        if self["state"] != "disabled":
            self.config(bg=self._color_hover, relief="flat")

    def _al_salir(self, _evento):
        if self["state"] != "disabled":
            self.config(bg=self._color_normal)

    def _al_presionar(self, _evento):
        if self["state"] != "disabled":
            self.config(relief="sunken", padx=15, pady=9)

    def _al_soltar(self, _evento):
        if self["state"] != "disabled":
            self.config(relief="flat", padx=16, pady=10)

    def actualizar_colores(self, color_normal, color_hover):
        self._color_normal = color_normal
        self._color_hover = color_hover
        self.config(bg=color_normal, activebackground=color_hover)


class TarjetaProducto(tk.Frame):
    """
    Tarjeta grande estilo 'producto de punto de venta': usada para mostrar
    estadisticas rapidas en la pantalla de Proyecto. Tiene borde, color de
    acento y efecto hover sutil.
    """

    def __init__(self, master, titulo, valor, color_fondo, color_fondo_hover, color_texto="white",
                 font_familia="Segoe UI", **kwargs):
        super().__init__(master, bg=color_fondo, highlightthickness=0, bd=0, **kwargs)
        self._color_normal = color_fondo
        self._color_hover = color_fondo_hover
        self.config(cursor="hand2")
        interior = tk.Frame(self, bg=color_fondo)
        interior.pack(fill="both", expand=True, padx=18, pady=16)
        self._interior = interior
        tk.Label(interior, text=valor, font=(font_familia, 26, "bold"), bg=color_fondo,
                 fg=color_texto).pack(anchor="w")
        tk.Label(interior, text=titulo, font=(font_familia, 10, "bold"), bg=color_fondo,
                 fg=color_texto).pack(anchor="w", pady=(4, 0))
        for widget in (self, interior, *interior.winfo_children()):
            widget.bind("<Enter>", self._al_entrar)
            widget.bind("<Leave>", self._al_salir)

    def _al_entrar(self, _evento):
        self.config(bg=self._color_hover)
        self._interior.config(bg=self._color_hover)
        for hijo in self._interior.winfo_children():
            hijo.config(bg=self._color_hover)

    def _al_salir(self, _evento):
        self.config(bg=self._color_normal)
        self._interior.config(bg=self._color_normal)
        for hijo in self._interior.winfo_children():
            hijo.config(bg=self._color_normal)


class EstudioIAApp(tk.Tk):
    def __init__(self):
        super().__init__()
        self.title(TITULO_VENTANA)
        self.geometry("1180x720")
        self.minsize(860, 560)

        self.fuente = fuente_familia_disponible()

        self.tema_actual = "claro"
        self.datos = None
        self.config_api = config_mod.cargar_config()
        self.seccion_actual = "inicio"
        self._ayuda_visible = False
        self._progreso_anim_id = None
        self._mostrando_clave = False

        self._cargar_o_iniciar()

        self.protocol("WM_DELETE_WINDOW", self._al_cerrar)
        self.seccion_actual = "progreso" if self._hay_proyecto() else "inicio"
        self._renderizar_seccion()

    # ------------------------------------------------------------------
    # Utilidades generales
    # ------------------------------------------------------------------
    def colores(self):
        return TEMAS[self.tema_actual]

    def f(self, tam, peso="normal"):
        """Atajo para construir una tupla de fuente con la familia elegida."""
        return (self.fuente, tam, peso) if peso != "normal" else (self.fuente, tam)

    def _cargar_o_iniciar(self):
        datos = storage.cargar_datos()
        if datos:
            self.datos = datos
            self.tema_actual = datos.get("tema", "claro")
        else:
            self.datos = storage.datos_vacios()

    def _guardar(self, silencioso=True):
        self.datos["tema"] = self.tema_actual
        storage.guardar_datos(self.datos)
        if not silencioso:
            messagebox.showinfo("Guardado", "El progreso se guardo correctamente.")

    def _al_cerrar(self):
        try:
            self._guardar(silencioso=True)
        except Exception:
            pass
        self.destroy()

    def _limpiar_ventana(self):
        for w in self.winfo_children():
            w.destroy()

    def _hay_proyecto(self):
        return bool(self.datos.get("proyecto", {}).get("nombre")) and bool(self.datos.get("pasos"))

    def _hay_nombre_proyecto(self):
        return bool(self.datos.get("proyecto", {}).get("nombre"))

    # ------------------------------------------------------------------
    # Llamadas a la API en segundo plano (nunca bloquean la interfaz)
    # ------------------------------------------------------------------
    def _ejecutar_en_segundo_plano(self, funcion, al_terminar):
        """
        Ejecuta 'funcion' (sin argumentos) en un hilo aparte. Cuando termina,
        llama a 'al_terminar(resultado, error)' desde el hilo principal de
        tkinter (vía self.after), que es el unico lugar seguro para tocar
        widgets. La llamada HTTP nunca corre en el hilo de la interfaz.
        """
        resultado = {}

        def trabajo():
            try:
                resultado["valor"] = funcion()
                resultado["ok"] = True
            except Exception as e:  # noqa: BLE001 - se reporta tal cual a la UI
                resultado["error"] = e
                resultado["ok"] = False

        hilo = threading.Thread(target=trabajo, daemon=True)
        hilo.start()

        def revisar():
            if hilo.is_alive():
                self.after(80, revisar)
                return
            if resultado.get("ok"):
                al_terminar(resultado.get("valor"), None)
            else:
                al_terminar(None, resultado.get("error"))

        self.after(80, revisar)

    def _mensaje_error_api(self, error):
        if isinstance(error, api_claude.ClaudeAPIError):
            return error.mensaje_usuario
        return f"Ocurrio un error inesperado: {error}"

    def _invitar_a_configurar_clave(self):
        ir = messagebox.askyesno(
            "Configura tu clave de API",
            "Todavia no has configurado una clave de API de Anthropic.\n\n"
            "Esta funcion necesita conectarse a Claude para ayudarte. "
            "¿Quieres ir a la pantalla de Configuracion ahora?",
        )
        if ir:
            self._navegar("configuracion")

    def _animacion_puntos(self, etiqueta, base_texto, contador=None):
        """Animacion simple de 'puntos girando' para indicar carga, sin bloquear la UI."""
        if contador is None:
            contador = [0]
        if not etiqueta.winfo_exists():
            return
        puntos = "." * (contador[0] % 4)
        etiqueta.config(text=f"{base_texto}{puntos}")
        contador[0] += 1
        etiqueta._anim_id = self.after(350, lambda: self._animacion_puntos(etiqueta, base_texto, contador))

    def _detener_animacion(self, etiqueta):
        anim_id = getattr(etiqueta, "_anim_id", None)
        if anim_id is not None:
            try:
                self.after_cancel(anim_id)
            except Exception:
                pass

    # ------------------------------------------------------------------
    # Marco base: barra lateral + ticket superior + contenido
    # ------------------------------------------------------------------
    def _navegar(self, seccion):
        if seccion == self.seccion_actual:
            return
        self.seccion_actual = seccion
        self._renderizar_seccion()

    def _renderizar_seccion(self):
        self._limpiar_ventana()
        c = self.colores()
        self.configure(bg=c["bg"])

        raiz = tk.Frame(self, bg=c["bg"])
        raiz.pack(fill="both", expand=True)

        self._construir_sidebar(raiz)

        columna_derecha = tk.Frame(raiz, bg=c["bg"])
        columna_derecha.pack(side="left", fill="both", expand=True)

        self._construir_ticket(columna_derecha)

        self._marco_contenido = tk.Frame(columna_derecha, bg=c["bg"])
        self._marco_contenido.pack(fill="both", expand=True, padx=24, pady=(4, 18))

        despachador = {
            "inicio": self._render_inicio,
            "plan": self._render_plan,
            "progreso": self._render_progreso,
            "configuracion": self._render_configuracion,
            "acerca": self._render_acerca_de,
        }
        despachador.get(self.seccion_actual, self._render_inicio)(self._marco_contenido)
        self._animar_entrada_seccion(self._marco_contenido)

    def _animar_entrada_seccion(self, marco):
        """Transicion animada simple (fundido) al cambiar de seccion en la barra lateral."""
        c = self.colores()
        color_inicio = c["accent_light"]
        color_fin = c["bg"]
        pasos_animacion = 10

        def paso(i=0):
            if not marco.winfo_exists():
                return
            t = i / pasos_animacion
            color = interpolar_color(color_inicio, color_fin, t)
            try:
                marco.config(bg=color)
            except tk.TclError:
                return
            if i < pasos_animacion:
                self.after(14, lambda: paso(i + 1))

        paso()

    def _construir_sidebar(self, raiz):
        c = self.colores()
        sidebar = tk.Frame(raiz, bg=c["sidebar_bg"], width=230)
        sidebar.pack(side="left", fill="y")
        sidebar.pack_propagate(False)

        marco_marca = tk.Frame(sidebar, bg=c["sidebar_bg"])
        marco_marca.pack(fill="x", padx=18, pady=(22, 18))
        tk.Label(marco_marca, text="🧠 " + NOMBRE_APP, font=self.f(14, "bold"),
                 bg=c["sidebar_bg"], fg=c["sidebar_fg"]).pack(anchor="w")
        tk.Label(marco_marca, text="Estudio de Código con IA", font=self.f(9),
                 bg=c["sidebar_bg"], fg=c["sidebar_fg_suave"]).pack(anchor="w", pady=(2, 0))

        tk.Frame(sidebar, bg=c["border"], height=1).pack(fill="x", padx=18, pady=(0, 10))

        for clave, icono, etiqueta in SECCIONES:
            self._crear_boton_sidebar(sidebar, clave, icono, etiqueta)

        tk.Frame(sidebar, bg=c["sidebar_bg"]).pack(fill="both", expand=True)

        tk.Frame(sidebar, bg=c["border"], height=1).pack(fill="x", padx=18, pady=(0, 10))
        texto_tema = "☀ Tema claro" if self.tema_actual == "oscuro" else "🌙 Tema oscuro"
        boton_tema = tk.Label(sidebar, text=texto_tema, font=self.f(9, "bold"),
                               bg=c["sidebar_bg"], fg=c["sidebar_fg_suave"], cursor="hand2",
                               anchor="w", padx=18, pady=8)
        boton_tema.pack(fill="x")
        boton_tema.bind("<Button-1>", lambda e: self._alternar_tema())
        boton_tema.bind("<Enter>", lambda e: boton_tema.config(fg=c["sidebar_fg"]))
        boton_tema.bind("<Leave>", lambda e: boton_tema.config(fg=c["sidebar_fg_suave"]))

        tk.Label(sidebar, text="Hecho con Claude (Anthropic)", font=self.f(8),
                 bg=c["sidebar_bg"], fg=c["sidebar_fg_suave"], anchor="w", padx=18
                 ).pack(fill="x", pady=(0, 16))

    def _crear_boton_sidebar(self, sidebar, clave, icono, etiqueta):
        c = self.colores()
        activo = clave == self.seccion_actual
        bg_normal = c["sidebar_activo"] if activo else c["sidebar_bg"]
        fg_normal = "white" if activo else c["sidebar_fg"]

        boton = tk.Label(
            sidebar, text=f"  {icono}   {etiqueta}", font=self.f(11, "bold" if activo else "normal"),
            bg=bg_normal, fg=fg_normal, anchor="w", padx=12, pady=12, cursor="hand2",
        )
        boton.pack(fill="x", padx=10, pady=3)

        def al_entrar(_e):
            if clave != self.seccion_actual:
                boton.config(bg=c["accent_light"], fg=c["fg"] if self.tema_actual == "claro" else c["sidebar_fg"])

        def al_salir(_e):
            if clave != self.seccion_actual:
                boton.config(bg=c["sidebar_bg"], fg=c["sidebar_fg"])

        boton.bind("<Button-1>", lambda e: self._navegar(clave))
        boton.bind("<Enter>", al_entrar)
        boton.bind("<Leave>", al_salir)

    def _construir_ticket(self, padre):
        """Panel superior tipo 'ticket de caja': proyecto, lenguaje, paso X de N y progreso."""
        c = self.colores()
        ticket = tk.Frame(padre, bg=c["ticket_bg"])
        ticket.pack(fill="x")

        interior = tk.Frame(ticket, bg=c["ticket_bg"])
        interior.pack(fill="x", padx=24, pady=14)

        proyecto = self.datos.get("proyecto", {})
        pasos = self.datos.get("pasos") or []
        total = len(pasos)
        completados = sum(1 for p in pasos if p.get("completado"))
        paso_num = min(self.datos.get("paso_actual", 1), total) if total else 0
        porcentaje = int(round((completados / total) * 100)) if total else 0

        fila_arriba = tk.Frame(interior, bg=c["ticket_bg"])
        fila_arriba.pack(fill="x")

        nombre = proyecto.get("nombre") or "Sin proyecto activo todavia"
        tk.Label(fila_arriba, text=f"🧾 {nombre}", font=self.f(13, "bold"),
                 bg=c["ticket_bg"], fg=c["ticket_fg"]).pack(side="left")
        if proyecto.get("lenguaje"):
            tk.Label(fila_arriba, text=f"  ·  {proyecto.get('lenguaje')}", font=self.f(11),
                     bg=c["ticket_bg"], fg=c["ticket_fg_suave"]).pack(side="left")

        texto_paso = f"Paso {paso_num} de {total}" if total else "Sin pasos todavia"
        tk.Label(fila_arriba, text=texto_paso, font=self.f(11, "bold"),
                 bg=c["ticket_bg"], fg=c["ticket_fg"]).pack(side="right")

        fila_barra = tk.Frame(interior, bg=c["ticket_bg"])
        fila_barra.pack(fill="x", pady=(8, 0))

        self._progreso_var = tk.DoubleVar(value=0)
        estilo = ttk.Style()
        try:
            estilo.theme_use(estilo.theme_use())
            estilo.configure("Ticket.Horizontal.TProgressbar", troughcolor=c["bg_card"],
                              background=c["card_verde"], bordercolor=c["ticket_bg"], lightcolor=c["card_verde"],
                              darkcolor=c["card_verde"])
        except tk.TclError:
            pass
        self._barra_progreso = ttk.Progressbar(
            fila_barra, orient="horizontal", mode="determinate", variable=self._progreso_var,
            maximum=100, style="Ticket.Horizontal.TProgressbar",
        )
        self._barra_progreso.pack(fill="x", side="left", expand=True)

        self._etiqueta_porcentaje = tk.Label(fila_barra, text=f"{porcentaje}%", font=self.f(10, "bold"),
                                              bg=c["ticket_bg"], fg=c["ticket_fg"])
        self._etiqueta_porcentaje.pack(side="left", padx=(10, 0))

        self._objetivo_progreso = porcentaje
        self._animar_progreso_ticket()

    def _animar_progreso_ticket(self):
        if self._progreso_anim_id is not None:
            try:
                self.after_cancel(self._progreso_anim_id)
            except Exception:
                pass

        def avanzar():
            if not self._barra_progreso.winfo_exists():
                return
            actual = self._progreso_var.get()
            objetivo = self._objetivo_progreso
            if abs(actual - objetivo) < 0.6:
                self._progreso_var.set(objetivo)
                self._etiqueta_porcentaje.config(text=f"{int(round(objetivo))}%")
                return
            nuevo = actual + (objetivo - actual) * 0.25
            self._progreso_var.set(nuevo)
            self._etiqueta_porcentaje.config(text=f"{int(round(nuevo))}%")
            self._progreso_anim_id = self.after(16, avanzar)

        avanzar()

    def _refrescar(self):
        """Vuelve a dibujar la seccion actual (tras un cambio de datos)."""
        self._renderizar_seccion()

    # ------------------------------------------------------------------
    # Panel de ayuda colapsable (reutilizable en varias secciones)
    # ------------------------------------------------------------------
    def _barra_ayuda(self, padre):
        c = self.colores()
        marco = tk.Frame(padre, bg=c["bg"])
        marco.pack(fill="x", pady=(14, 0))

        contenido = tk.Label(marco, text=AYUDA_TEXTO, justify="left", anchor="w",
                              bg=c["accent_light"], fg=c["fg"], font=self.f(9),
                              wraplength=820, padx=14, pady=10)

        def alternar():
            self._ayuda_visible = not self._ayuda_visible
            if self._ayuda_visible:
                contenido.pack(fill="x", pady=(6, 0))
                boton.config(text="Ocultar ayuda ▲")
            else:
                contenido.pack_forget()
                boton.config(text="¿Cómo funciona esto? (ayuda) ▼")

        boton = tk.Label(marco, text="¿Cómo funciona esto? (ayuda) ▼", bg=c["bg"], fg=c["accent"],
                          font=self.f(9, "underline"), cursor="hand2")
        boton.pack(anchor="w")
        boton.bind("<Button-1>", lambda e: alternar())
        if self._ayuda_visible:
            contenido.pack(fill="x", pady=(6, 0))
            boton.config(text="Ocultar ayuda ▲")

    # ------------------------------------------------------------------
    # SECCION: Proyecto (Inicio)
    # ------------------------------------------------------------------
    def _render_inicio(self, padre):
        c = self.colores()

        canvas = tk.Canvas(padre, bg=c["bg"], highlightthickness=0)
        scroll = tk.Scrollbar(padre, orient="vertical", command=canvas.yview)
        contenedor = tk.Frame(canvas, bg=c["bg"])
        contenedor.bind("<Configure>", lambda e: canvas.configure(scrollregion=canvas.bbox("all")))
        canvas.create_window((0, 0), window=contenedor, anchor="nw", width=900)
        canvas.configure(yscrollcommand=scroll.set)
        canvas.pack(side="left", fill="both", expand=True)
        scroll.pack(side="right", fill="y")

        proyecto = self.datos.get("proyecto", {})

        tk.Label(contenedor, text="Tu proyecto", font=self.f(20, "bold"),
                 bg=c["bg"], fg=c["fg"]).pack(anchor="w", pady=(4, 2))
        tk.Label(
            contenedor,
            text="Describe que quieres construir y elige el lenguaje. Esto es lo que la IA "
                 "usara para armar tu plan de pasos.",
            font=self.f(10), bg=c["bg"], fg=c["fg_suave"], wraplength=820, justify="left",
        ).pack(anchor="w", pady=(0, 16))

        if self._hay_proyecto():
            pasos = self.datos.get("pasos") or []
            total = len(pasos)
            completados = sum(1 for p in pasos if p.get("completado"))
            porcentaje = int(round((completados / total) * 100)) if total else 0

            marco_tarjetas = tk.Frame(contenedor, bg=c["bg"])
            marco_tarjetas.pack(fill="x", pady=(0, 18))
            TarjetaProducto(marco_tarjetas, "PASOS TOTALES", str(total),
                             c["card_morado"], c["card_morado_hover"]).pack(
                side="left", expand=True, fill="both", padx=(0, 10))
            TarjetaProducto(marco_tarjetas, "COMPLETADOS", str(completados),
                             c["card_verde"], c["card_verde_hover"]).pack(
                side="left", expand=True, fill="both", padx=10)
            TarjetaProducto(marco_tarjetas, "PROGRESO", f"{porcentaje}%",
                             c["card_naranja"], c["card_naranja_hover"]).pack(
                side="left", expand=True, fill="both", padx=(10, 0))

            fila_accesos = tk.Frame(contenedor, bg=c["bg"])
            fila_accesos.pack(fill="x", pady=(0, 18))
            BotonDinamico(fila_accesos, "🚀 Continuar mi progreso", lambda: self._navegar("progreso"),
                          c["accent"], c["accent_hover"], font_familia=self.fuente).pack(side="left", padx=(0, 10))
            BotonDinamico(fila_accesos, "📝 Ver / regenerar plan de pasos", lambda: self._navegar("plan"),
                          c["card_azul"], c["card_azul_hover"], font_familia=self.fuente).pack(side="left")

        tarjeta = tk.Frame(contenedor, bg=c["bg_card"], highlightbackground=c["border"], highlightthickness=1)
        tarjeta.pack(fill="x")

        interior = tk.Frame(tarjeta, bg=c["bg_card"])
        interior.pack(fill="both", expand=True, padx=28, pady=24)

        tk.Label(interior, text="Nombre del proyecto", font=self.f(10, "bold"),
                 bg=c["bg_card"], fg=c["fg"]).pack(anchor="w")
        entrada_nombre = tk.Entry(interior, font=self.f(11), bg=c["entry_bg"], fg=c["fg"],
                                   insertbackground=c["fg"], relief="solid", bd=1)
        entrada_nombre.pack(fill="x", pady=(4, 16))
        entrada_nombre.insert(0, proyecto.get("nombre", ""))

        tk.Label(interior, text="Descripción breve", font=self.f(10, "bold"),
                 bg=c["bg_card"], fg=c["fg"]).pack(anchor="w")
        texto_descripcion = tk.Text(interior, height=4, font=self.f(10), bg=c["entry_bg"], fg=c["fg"],
                                     insertbackground=c["fg"], relief="solid", bd=1, wrap="word")
        texto_descripcion.pack(fill="x", pady=(4, 16))
        texto_descripcion.insert("1.0", proyecto.get("descripcion", ""))

        tk.Label(interior, text="Lenguaje de programación", font=self.f(10, "bold"),
                 bg=c["bg_card"], fg=c["fg"]).pack(anchor="w")

        lenguaje_var = tk.StringVar(value=proyecto.get("lenguaje") or LENGUAJE_RECOMENDADO)
        fila_lenguajes = tk.Frame(interior, bg=c["bg_card"])
        fila_lenguajes.pack(fill="x", pady=(6, 20))
        for lenguaje in LENGUAJES:
            etiqueta = lenguaje + ("  (recomendado)" if lenguaje == LENGUAJE_RECOMENDADO else "")
            rb = tk.Radiobutton(
                fila_lenguajes, text=etiqueta, variable=lenguaje_var, value=lenguaje,
                bg=c["bg_card"], fg=c["fg"], selectcolor=c["accent_light"],
                activebackground=c["bg_card"], font=self.f(10),
            )
            rb.pack(side="left", padx=(0, 14), pady=4)

        error_var = tk.StringVar(value="")
        tk.Label(interior, textvariable=error_var, fg=c["danger"], bg=c["bg_card"],
                 font=self.f(9)).pack(anchor="w")

        def guardar_y_continuar():
            nombre = entrada_nombre.get().strip()
            descripcion = texto_descripcion.get("1.0", "end").strip()
            if not nombre:
                error_var.set("Por favor escribe un nombre para tu proyecto.")
                return
            self.datos["proyecto"] = {
                "nombre": nombre,
                "descripcion": descripcion,
                "lenguaje": lenguaje_var.get(),
            }
            self._guardar()
            self._navegar("plan")

        fila_botones = tk.Frame(interior, bg=c["bg_card"])
        fila_botones.pack(anchor="e", pady=(10, 0))
        texto_boton = "Guardar y continuar al plan →" if not self._hay_proyecto() else "Guardar cambios"
        BotonDinamico(fila_botones, texto_boton, guardar_y_continuar,
                      c["accent"], c["accent_hover"], font_familia=self.fuente).pack(side="right")

        if self._hay_proyecto():
            BotonDinamico(fila_botones, "🗑 Nuevo proyecto", self._reiniciar_proyecto,
                          c["danger"], c["danger_hover"], font_familia=self.fuente).pack(side="right", padx=(0, 10))

        self._barra_ayuda(contenedor)

    # ------------------------------------------------------------------
    # SECCION: Plan de pasos (generar con IA o pegar manualmente)
    # ------------------------------------------------------------------
    def _render_plan(self, padre):
        c = self.colores()

        if not self._hay_nombre_proyecto():
            tk.Label(padre, text="Primero describe tu proyecto", font=self.f(16, "bold"),
                     bg=c["bg"], fg=c["fg"]).pack(anchor="w", pady=(10, 6))
            tk.Label(padre, text="Ve a la sección 'Proyecto' y guarda un nombre antes de crear un plan.",
                     font=self.f(10), bg=c["bg"], fg=c["fg_suave"]).pack(anchor="w", pady=(0, 14))
            BotonDinamico(padre, "Ir a Proyecto →", lambda: self._navegar("inicio"),
                          c["accent"], c["accent_hover"], font_familia=self.fuente).pack(anchor="w")
            return

        proyecto = self.datos["proyecto"]

        tk.Label(padre, text="Plan de pasos", font=self.f(18, "bold"),
                 bg=c["bg"], fg=c["fg"]).pack(anchor="w")
        tk.Label(padre, text=f"Para: {proyecto['nombre']} ({proyecto['lenguaje']})",
                 font=self.f(10), bg=c["bg"], fg=c["fg_suave"]).pack(anchor="w", pady=(2, 16))

        # --- Bloque: generar con IA ---
        tarjeta_ia = tk.Frame(padre, bg=c["bg_card"], highlightbackground=c["border"], highlightthickness=1)
        tarjeta_ia.pack(fill="x", pady=(0, 14))
        interior_ia = tk.Frame(tarjeta_ia, bg=c["bg_card"])
        interior_ia.pack(fill="x", padx=22, pady=18)

        tk.Label(interior_ia, text="Generar automáticamente con Claude", font=self.f(12, "bold"),
                 bg=c["bg_card"], fg=c["fg"]).pack(anchor="w")
        tk.Label(interior_ia,
                 text="Claude dividirá tu proyecto en 5 a 10 pasos pequeños y educativos.",
                 font=self.f(9), bg=c["bg_card"], fg=c["fg_suave"]).pack(anchor="w", pady=(2, 10))

        fila_ia = tk.Frame(interior_ia, bg=c["bg_card"])
        fila_ia.pack(fill="x")
        boton_generar = BotonDinamico(fila_ia, "✨ Generar plan con IA", None,
                                       c["card_morado"], c["card_morado_hover"], font_familia=self.fuente)
        boton_generar.pack(side="left")

        barra_carga = ttk.Progressbar(fila_ia, orient="horizontal", mode="indeterminate", length=160)
        etiqueta_estado_ia = tk.Label(fila_ia, text="", font=self.f(9, "italic"),
                                       bg=c["bg_card"], fg=c["fg_suave"])

        def poner_cargando(cargando, texto=""):
            if cargando:
                boton_generar.config(state="disabled")
                barra_carga.pack(side="left", padx=12)
                barra_carga.start(12)
                etiqueta_estado_ia.config(text=texto)
                etiqueta_estado_ia.pack(side="left", padx=(6, 0))
            else:
                boton_generar.config(state="normal")
                barra_carga.stop()
                barra_carga.pack_forget()
                etiqueta_estado_ia.config(text=texto)
                if texto:
                    etiqueta_estado_ia.pack(side="left", padx=(6, 0))
                else:
                    etiqueta_estado_ia.pack_forget()

        def aplicar_plan_generado(pasos_nuevos):
            pasos_previos = self.datos.get("pasos") or []
            if pasos_previos:
                if not messagebox.askyesno(
                    "Reemplazar plan",
                    "Ya tenías un plan guardado. ¿Quieres reemplazarlo con el nuevo plan "
                    "generado por Claude? Se perderá el progreso de notas de los pasos actuales.",
                ):
                    return
            nuevos = []
            for item in pasos_nuevos:
                nuevos.append({
                    "numero": item["numero"],
                    "titulo": item["titulo"],
                    "descripcion": item["descripcion"],
                    "criterio_completado": item["criterio_completado"],
                    "completado": False,
                    "nota": "",
                    "ayuda_solicitada": 0,
                    "texto": item["titulo"],
                })
            self.datos["pasos"] = nuevos
            self.datos["paso_actual"] = 1
            self._guardar()
            self._navegar("progreso")

        def generar_con_ia():
            if not config_mod.hay_clave_configurada(self.config_api):
                self._invitar_a_configurar_clave()
                return
            poner_cargando(True, "Claude está pensando")
            self._animacion_puntos(etiqueta_estado_ia, "Claude está pensando")

            def tarea():
                return api_claude.generar_plan_pasos(
                    self.config_api["api_key"], self.config_api["modelo"],
                    proyecto["nombre"], proyecto["descripcion"], proyecto["lenguaje"],
                )

            def al_terminar(resultado, error):
                self._detener_animacion(etiqueta_estado_ia)
                poner_cargando(False)
                if error:
                    messagebox.showerror("No se pudo generar el plan", self._mensaje_error_api(error))
                    return
                aplicar_plan_generado(resultado)

            self._ejecutar_en_segundo_plano(tarea, al_terminar)

        boton_generar.config(command=generar_con_ia)

        # --- Bloque: pegar plan manualmente ---
        tarjeta_manual = tk.Frame(padre, bg=c["bg_card"], highlightbackground=c["border"], highlightthickness=1)
        tarjeta_manual.pack(fill="both", expand=True)
        interior_manual = tk.Frame(tarjeta_manual, bg=c["bg_card"])
        interior_manual.pack(fill="both", expand=True, padx=22, pady=18)

        tk.Label(interior_manual, text="O pega tu propio plan (una línea = un paso)",
                 font=self.f(12, "bold"), bg=c["bg_card"], fg=c["fg"]).pack(anchor="w")
        tk.Label(interior_manual,
                 text="Útil si no tienes clave de API configurada, o si ya te dieron un plan en otra conversación.",
                 font=self.f(9), bg=c["bg_card"], fg=c["fg_suave"]).pack(anchor="w", pady=(2, 10))

        marco_texto = tk.Frame(interior_manual, bg=c["bg_card"])
        marco_texto.pack(fill="both", expand=True)
        scrollbar = tk.Scrollbar(marco_texto)
        scrollbar.pack(side="right", fill="y")
        caja_texto = tk.Text(marco_texto, font=("Consolas", 10), bg=c["entry_bg"], fg=c["fg"],
                              insertbackground=c["fg"], relief="solid", bd=1, wrap="word",
                              yscrollcommand=scrollbar.set, height=8)
        caja_texto.pack(fill="both", expand=True)
        scrollbar.config(command=caja_texto.yview)

        pasos_previos = self.datos.get("pasos") or []
        if pasos_previos:
            caja_texto.insert("1.0", "\n".join(storage._titulo_paso(p) for p in pasos_previos))

        fila_inferior = tk.Frame(interior_manual, bg=c["bg_card"])
        fila_inferior.pack(fill="x", pady=(14, 0))

        contador_var = tk.StringVar(value="0 pasos detectados")
        tk.Label(fila_inferior, textvariable=contador_var, font=self.f(10, "bold"),
                 bg=c["bg_card"], fg=c["accent"]).pack(side="left")

        def contar_pasos(_evento=None):
            lineas = [l.strip() for l in caja_texto.get("1.0", "end").splitlines()]
            lineas = [l for l in lineas if l]
            contador_var.set(f"{len(lineas)} pasos detectados")

        caja_texto.bind("<KeyRelease>", contar_pasos)
        contar_pasos()

        def crear_plan_manual():
            lineas = [l.strip() for l in caja_texto.get("1.0", "end").splitlines()]
            lineas = [l for l in lineas if l]
            if not lineas:
                messagebox.showwarning("Plan vacío", "Pega al menos un paso antes de crear el plan.")
                return
            if pasos_previos and len(pasos_previos) == len(lineas):
                if not messagebox.askyesno(
                    "Reemplazar plan",
                    "Ya tenías un plan guardado. ¿Quieres reemplazarlo?",
                ):
                    return
            nuevos_pasos = []
            for i, texto in enumerate(lineas, start=1):
                anterior = pasos_previos[i - 1] if i - 1 < len(pasos_previos) else None
                if anterior and storage._titulo_paso(anterior) == texto:
                    nuevos_pasos.append(anterior)
                else:
                    nuevos_pasos.append({
                        "numero": i, "titulo": texto, "descripcion": "", "criterio_completado": "",
                        "completado": False, "nota": "", "ayuda_solicitada": 0, "texto": texto,
                    })
            self.datos["pasos"] = nuevos_pasos
            self.datos["paso_actual"] = 1
            self._guardar()
            self._navegar("progreso")

        BotonDinamico(fila_inferior, "Crear plan desde el texto", crear_plan_manual,
                      c["accent"], c["accent_hover"], font_familia=self.fuente).pack(side="right")

    # ------------------------------------------------------------------
    # SECCION: Progreso (un paso a la vez)
    # ------------------------------------------------------------------
    def _render_progreso(self, padre):
        c = self.colores()
        if not self._hay_proyecto():
            tk.Label(padre, text="Todavía no tienes un plan de pasos", font=self.f(16, "bold"),
                     bg=c["bg"], fg=c["fg"]).pack(anchor="w", pady=(10, 6))
            tk.Label(padre, text="Crea tu plan de pasos primero (con IA o pegándolo manualmente).",
                     font=self.f(10), bg=c["bg"], fg=c["fg_suave"]).pack(anchor="w", pady=(0, 14))
            BotonDinamico(padre, "Ir al plan de pasos →", lambda: self._navegar("plan"),
                          c["accent"], c["accent_hover"], font_familia=self.fuente).pack(anchor="w")
            return

        fila_top = tk.Frame(padre, bg=c["bg"])
        fila_top.pack(fill="x")
        BotonDinamico(fila_top, "💾 Guardar", lambda: self._guardar(silencioso=False),
                      c["border"], c["border"], color_texto=c["fg"], font_familia=self.fuente).pack(side="right", padx=4)
        BotonDinamico(fila_top, "📤 Exportar progreso", self._exportar_progreso,
                      c["border"], c["border"], color_texto=c["fg"], font_familia=self.fuente).pack(side="right", padx=4)

        cuerpo = tk.Frame(padre, bg=c["bg"])
        cuerpo.pack(fill="both", expand=True, pady=(12, 0))

        sidebar = tk.Frame(cuerpo, bg=c["bg_card"], width=220, highlightbackground=c["border"], highlightthickness=1)
        sidebar.pack(side="left", fill="y")
        sidebar.pack_propagate(False)

        tk.Label(sidebar, text="Pasos del plan", font=self.f(11, "bold"), bg=c["bg_card"], fg=c["fg"]).pack(
            anchor="w", padx=14, pady=(14, 6)
        )

        marco_scroll = tk.Frame(sidebar, bg=c["bg_card"])
        marco_scroll.pack(fill="both", expand=True)
        canvas_sidebar = tk.Canvas(marco_scroll, bg=c["bg_card"], highlightthickness=0)
        scroll_y = tk.Scrollbar(marco_scroll, orient="vertical", command=canvas_sidebar.yview)
        lista_pasos_frame = tk.Frame(canvas_sidebar, bg=c["bg_card"])

        lista_pasos_frame.bind(
            "<Configure>", lambda e: canvas_sidebar.configure(scrollregion=canvas_sidebar.bbox("all"))
        )
        canvas_sidebar.create_window((0, 0), window=lista_pasos_frame, anchor="nw")
        canvas_sidebar.configure(yscrollcommand=scroll_y.set)
        canvas_sidebar.pack(side="left", fill="both", expand=True)
        scroll_y.pack(side="right", fill="y")

        paso_actual_num = self.datos.get("paso_actual", 1)
        numero_mostrado = getattr(self, "_numero_paso_mostrado", paso_actual_num)
        if numero_mostrado > len(self.datos["pasos"]):
            numero_mostrado = paso_actual_num

        for paso in self.datos["pasos"]:
            n = paso["numero"]
            desbloqueado = n <= paso_actual_num or paso.get("completado")
            if paso.get("completado"):
                bg_pill, fg_pill = c["pill_done"], "white"
            elif n == paso_actual_num:
                bg_pill, fg_pill = c["pill_current"], "white"
            else:
                bg_pill, fg_pill = c["pill_locked"], c["pill_locked_fg"]

            titulo_corto = storage._titulo_paso(paso)
            pastilla = tk.Label(
                lista_pasos_frame,
                text=f" {n}. {titulo_corto[:24]}{'...' if len(titulo_corto) > 24 else ''} ",
                bg=bg_pill, fg=fg_pill, font=self.f(9, "bold" if n == numero_mostrado else "normal"),
                anchor="w", padx=8, pady=8, wraplength=190, justify="left",
                relief="solid" if n == numero_mostrado else "flat",
                bd=2 if n == numero_mostrado else 0,
            )
            pastilla.pack(fill="x", padx=10, pady=4)
            if desbloqueado:
                pastilla.config(cursor="hand2")
                pastilla.bind("<Button-1>", lambda e, numero=n: self._ir_a_paso(numero))
                color_normal = bg_pill

                def al_entrar(_e, pastilla=pastilla, color=color_normal):
                    pastilla.config(bg=interpolar_color(color, "#000000", 0.12))

                def al_salir(_e, pastilla=pastilla, color=color_normal):
                    pastilla.config(bg=color)

                pastilla.bind("<Enter>", al_entrar)
                pastilla.bind("<Leave>", al_salir)

        self._marco_paso = tk.Frame(cuerpo, bg=c["bg"])
        self._marco_paso.pack(side="left", fill="both", expand=True, padx=(16, 0))

        self._dibujar_paso(numero_mostrado, animar=True)

    def _ir_a_paso(self, numero):
        paso_actual_num = self.datos.get("paso_actual", 1)
        paso = self._buscar_paso(numero)
        if numero > paso_actual_num and not paso.get("completado"):
            return  # Bloqueado: no se puede saltar a pasos futuros no desbloqueados
        self._numero_paso_mostrado = numero
        self._dibujar_paso(numero, animar=True)

    def _buscar_paso(self, numero):
        for p in self.datos["pasos"]:
            if p["numero"] == numero:
                return p
        return None

    def _dibujar_paso(self, numero, animar=False):
        c = self.colores()
        paso = self._buscar_paso(numero)
        if paso is None:
            return
        self._numero_paso_mostrado = numero

        for w in self._marco_paso.winfo_children():
            w.destroy()

        es_paso_actual_real = numero == self.datos.get("paso_actual", 1)
        solo_lectura = not es_paso_actual_real

        tarjeta = tk.Frame(self._marco_paso, bg=c["bg_card"], highlightbackground=c["border"], highlightthickness=2)
        tarjeta.pack(fill="both", expand=True)
        interior = tk.Frame(tarjeta, bg=c["bg_card"])
        interior.pack(fill="both", expand=True, padx=28, pady=22)

        encabezado = tk.Frame(interior, bg=c["bg_card"])
        encabezado.pack(fill="x")

        color_numero = c["pill_done"] if paso.get("completado") else c["pill_current"]
        circulo = tk.Label(encabezado, text=str(paso["numero"]), font=self.f(16, "bold"),
                            bg=color_numero, fg="white", width=3, height=1)
        circulo.pack(side="left")

        marco_titulo = tk.Frame(encabezado, bg=c["bg_card"])
        marco_titulo.pack(side="left", padx=(14, 0), fill="x", expand=True)
        tk.Label(marco_titulo, text=f"Paso {paso['numero']} de {len(self.datos['pasos'])}",
                 font=self.f(10, "bold"), bg=c["bg_card"], fg=c["accent"]).pack(anchor="w")
        tk.Label(marco_titulo, text=storage._titulo_paso(paso), font=self.f(14, "bold"),
                 bg=c["bg_card"], fg=c["fg"], wraplength=560, justify="left").pack(anchor="w")
        if solo_lectura:
            tk.Label(encabezado, text="(modo lectura)", font=self.f(9, "italic"),
                     bg=c["bg_card"], fg=c["fg_suave"]).pack(side="right")

        if paso.get("descripcion"):
            tk.Label(interior, text=paso["descripcion"], font=self.f(11), bg=c["bg_card"], fg=c["fg"],
                     wraplength=600, justify="left").pack(anchor="w", pady=(14, 6))
        if paso.get("criterio_completado"):
            tk.Label(interior, text=f"✔ Como saber que terminaste: {paso['criterio_completado']}",
                     font=self.f(9, "italic"), bg=c["bg_card"], fg=c["fg_suave"], wraplength=600,
                     justify="left").pack(anchor="w", pady=(0, 10))

        tk.Label(interior, text="Tus notas / código (qué hiciste, qué aprendiste):", font=self.f(10, "bold"),
                 bg=c["bg_card"], fg=c["fg"]).pack(anchor="w", pady=(6, 0))

        caja_notas = tk.Text(interior, height=7, font=("Consolas", 10), bg=c["entry_bg"], fg=c["fg"],
                              insertbackground=c["fg"], relief="solid", bd=1, wrap="word")
        caja_notas.pack(fill="both", expand=True, pady=(6, 10))
        caja_notas.insert("1.0", paso.get("nota", ""))

        def guardar_nota_en_memoria(_evento=None):
            paso["nota"] = caja_notas.get("1.0", "end").strip()

        caja_notas.bind("<KeyRelease>", guardar_nota_en_memoria)
        if solo_lectura:
            caja_notas.config(state="disabled")

        # Panel de retroalimentacion / pistas de la IA
        panel_ia = tk.Frame(interior, bg=c["accent_light"])
        etiqueta_ia = tk.Label(panel_ia, text="", font=self.f(9), bg=c["accent_light"], fg=c["fg"],
                                justify="left", anchor="w", wraplength=560, padx=12, pady=10)
        etiqueta_ia.pack(fill="x")

        def mostrar_panel_ia(texto):
            etiqueta_ia.config(text=texto)
            panel_ia.pack(fill="x", pady=(0, 10), before=fila_botones_ia if not solo_lectura else None)

        fila_botones_ia = tk.Frame(interior, bg=c["bg_card"])
        if not solo_lectura:
            fila_botones_ia.pack(fill="x", pady=(0, 10))

        boton_pista = BotonDinamico(fila_botones_ia, "💡 Pedir una pista", None,
                                     c["card_naranja"], c["card_naranja_hover"], font_familia=self.fuente)
        boton_revisar = BotonDinamico(fila_botones_ia, "✅ Revisar mi trabajo", None,
                                       c["card_azul"], c["card_azul_hover"], font_familia=self.fuente)
        if not solo_lectura:
            boton_pista.pack(side="left", padx=(0, 10))
            boton_revisar.pack(side="left")

        etiqueta_pensando = tk.Label(fila_botones_ia, text="", font=self.f(9, "italic"),
                                      bg=c["bg_card"], fg=c["fg_suave"])

        def pedir_pista():
            if not config_mod.hay_clave_configurada(self.config_api):
                self._invitar_a_configurar_clave()
                return
            boton_pista.config(state="disabled")
            boton_revisar.config(state="disabled")
            etiqueta_pensando.pack(side="left", padx=(10, 0))
            self._animacion_puntos(etiqueta_pensando, "Claude está pensando una pista")
            guardar_nota_en_memoria()
            nivel = paso.get("ayuda_solicitada", 0) + 1

            def tarea():
                return api_claude.pedir_pista(
                    self.config_api["api_key"], self.config_api["modelo"],
                    self.datos["proyecto"]["nombre"], self.datos["proyecto"]["lenguaje"],
                    paso, paso.get("nota", ""), nivel,
                )

            def al_terminar(resultado, error):
                self._detener_animacion(etiqueta_pensando)
                etiqueta_pensando.pack_forget()
                boton_pista.config(state="normal")
                boton_revisar.config(state="normal")
                if error:
                    messagebox.showerror("No se pudo obtener una pista", self._mensaje_error_api(error))
                    return
                paso["ayuda_solicitada"] = nivel
                self._guardar()
                mostrar_panel_ia(f"💡 Pista de Claude:\n{resultado}")

            self._ejecutar_en_segundo_plano(tarea, al_terminar)

        def revisar_trabajo():
            if not config_mod.hay_clave_configurada(self.config_api):
                self._invitar_a_configurar_clave()
                return
            boton_pista.config(state="disabled")
            boton_revisar.config(state="disabled")
            etiqueta_pensando.pack(side="left", padx=(10, 0))
            self._animacion_puntos(etiqueta_pensando, "Claude está revisando tu trabajo")
            guardar_nota_en_memoria()

            def tarea():
                return api_claude.revisar_trabajo(
                    self.config_api["api_key"], self.config_api["modelo"],
                    self.datos["proyecto"]["nombre"], self.datos["proyecto"]["lenguaje"],
                    paso, paso.get("nota", ""),
                )

            def al_terminar(resultado, error):
                self._detener_animacion(etiqueta_pensando)
                etiqueta_pensando.pack_forget()
                boton_pista.config(state="normal")
                boton_revisar.config(state="normal")
                if error:
                    messagebox.showerror("No se pudo revisar tu trabajo", self._mensaje_error_api(error))
                    return
                mostrar_panel_ia(f"✅ Retroalimentación de Claude:\n{resultado}")

            self._ejecutar_en_segundo_plano(tarea, al_terminar)

        boton_pista.config(command=pedir_pista)
        boton_revisar.config(command=revisar_trabajo)

        fila_inferior = tk.Frame(interior, bg=c["bg_card"])
        fila_inferior.pack(fill="x")

        completado_var = tk.BooleanVar(value=paso.get("completado", False))
        chk = tk.Checkbutton(
            fila_inferior, text="Marcar como completado", variable=completado_var,
            bg=c["bg_card"], fg=c["fg"], selectcolor=c["accent_light"], activebackground=c["bg_card"],
            font=self.f(10, "bold"), state=("disabled" if solo_lectura else "normal"),
        )
        chk.pack(side="left")

        boton_siguiente = BotonDinamico(fila_inferior, "Siguiente paso →", lambda: None,
                                         c["success"], c["success_hover"], font_familia=self.fuente)
        if not solo_lectura:
            boton_siguiente.pack(side="right")

        def actualizar_estado_boton():
            if completado_var.get():
                boton_siguiente.config(state="normal")
                boton_siguiente.actualizar_colores(c["success"], c["success_hover"])
            else:
                boton_siguiente.config(state="disabled")
                boton_siguiente.actualizar_colores(c["pill_locked"], c["pill_locked"])

        def al_marcar():
            paso["completado"] = completado_var.get()
            guardar_nota_en_memoria()
            self._guardar()
            actualizar_estado_boton()
            self._refrescar_sidebar_y_progreso()

        chk.config(command=al_marcar)

        def ir_siguiente():
            guardar_nota_en_memoria()
            paso["completado"] = True
            siguiente = numero + 1
            if siguiente <= len(self.datos["pasos"]):
                self.datos["paso_actual"] = siguiente
                self._guardar()
                self._numero_paso_mostrado = siguiente
                self._refrescar_sidebar_y_progreso()
            else:
                self._guardar()
                messagebox.showinfo("Felicidades", "¡Completaste todos los pasos del plan! 🎉")
                self._refrescar_sidebar_y_progreso()

        boton_siguiente.config(command=ir_siguiente)
        actualizar_estado_boton()

        if animar:
            self._animar_transicion_tarjeta(tarjeta)

    def _animar_transicion_tarjeta(self, tarjeta):
        """Efecto de 'fundido' simple: la tarjeta destella en el color de acento
        y se desvanece de vuelta a su color normal."""
        c = self.colores()
        color_inicio = c["accent_light"]
        color_fin = c["bg_card"]
        pasos_animacion = 14
        duracion_ms = 16

        def paso_animacion(i=0):
            if not tarjeta.winfo_exists():
                return
            t = i / pasos_animacion
            color = interpolar_color(color_inicio, color_fin, t)
            try:
                tarjeta.config(bg=color)
                for hijo in tarjeta.winfo_children():
                    if isinstance(hijo, tk.Frame):
                        hijo.config(bg=color)
            except tk.TclError:
                return
            if i < pasos_animacion:
                self.after(duracion_ms, lambda: paso_animacion(i + 1))

        paso_animacion()

    def _refrescar_sidebar_y_progreso(self):
        # Redibuja toda la seccion de progreso (sidebar incluido) para reflejar
        # cambios de estado (completado) en las pastillas y en el ticket superior.
        self._renderizar_seccion()

    # ------------------------------------------------------------------
    # SECCION: Configuracion (clave de API + modelo)
    # ------------------------------------------------------------------
    def _render_configuracion(self, padre):
        c = self.colores()

        tk.Label(padre, text="Configuración de la API de Claude", font=self.f(18, "bold"),
                 bg=c["bg"], fg=c["fg"]).pack(anchor="w")
        tk.Label(
            padre,
            text="Esta app se conecta directamente desde tu computadora a api.anthropic.com. "
                 "Tu clave se guarda solo en este equipo, nunca se envía a ningún otro lugar.",
            font=self.f(10), bg=c["bg"], fg=c["fg_suave"], wraplength=820, justify="left",
        ).pack(anchor="w", pady=(2, 16))

        tarjeta = tk.Frame(padre, bg=c["bg_card"], highlightbackground=c["border"], highlightthickness=1)
        tarjeta.pack(fill="x")
        interior = tk.Frame(tarjeta, bg=c["bg_card"])
        interior.pack(fill="both", expand=True, padx=26, pady=22)

        tk.Label(interior, text="Clave de API de Anthropic", font=self.f(11, "bold"),
                 bg=c["bg_card"], fg=c["fg"]).pack(anchor="w")
        tk.Label(interior, text="Consíguela en https://console.anthropic.com/",
                 font=self.f(9), bg=c["bg_card"], fg=c["fg_suave"]).pack(anchor="w", pady=(0, 6))

        marco_clave = tk.Frame(interior, bg=c["bg_card"])
        marco_clave.pack(fill="x", pady=(0, 18))
        entrada_clave = tk.Entry(marco_clave, font=self.f(11), bg=c["entry_bg"], fg=c["fg"],
                                  insertbackground=c["fg"], relief="solid", bd=1, show="•")
        entrada_clave.pack(side="left", fill="x", expand=True)
        entrada_clave.insert(0, self.config_api.get("api_key", ""))

        def alternar_mostrar_clave():
            self._mostrando_clave = not self._mostrando_clave
            entrada_clave.config(show="" if self._mostrando_clave else "•")
            boton_mostrar.config(text="Ocultar" if self._mostrando_clave else "Mostrar")

        boton_mostrar = BotonDinamico(marco_clave, "Mostrar", alternar_mostrar_clave,
                                      c["border"], c["border"], color_texto=c["fg"], font_familia=self.fuente)
        boton_mostrar.pack(side="left", padx=(8, 0))

        tk.Label(interior, text="Modelo de Claude", font=self.f(11, "bold"),
                 bg=c["bg_card"], fg=c["fg"]).pack(anchor="w")

        modelo_var = tk.StringVar(value=self.config_api.get("modelo") or config_mod.MODELO_RECOMENDADO)
        for modelo in config_mod.MODELOS_DISPONIBLES:
            marco_modelo = tk.Frame(interior, bg=c["bg_card"])
            marco_modelo.pack(fill="x", anchor="w", pady=2)
            tk.Radiobutton(
                marco_modelo, text=modelo["etiqueta"], variable=modelo_var, value=modelo["id"],
                bg=c["bg_card"], fg=c["fg"], selectcolor=c["accent_light"],
                activebackground=c["bg_card"], font=self.f(10, "bold"),
            ).pack(side="left")
            tk.Label(marco_modelo, text=f"  —  {modelo['descripcion']}",
                     bg=c["bg_card"], fg=c["fg_suave"], font=self.f(9)).pack(side="left")

        resultado_var = tk.StringVar(value="")
        etiqueta_resultado = tk.Label(interior, textvariable=resultado_var, font=self.f(9, "bold"),
                                       bg=c["bg_card"], fg=c["fg_suave"], wraplength=700, justify="left")

        fila_botones = tk.Frame(interior, bg=c["bg_card"])
        fila_botones.pack(fill="x", pady=(16, 0))

        def guardar_configuracion(silencioso=False):
            self.config_api = {
                "api_key": entrada_clave.get().strip(),
                "modelo": modelo_var.get(),
            }
            config_mod.guardar_config(self.config_api)
            if not silencioso:
                resultado_var.set("✔ Configuración guardada localmente en este equipo.")
                resultado_var_color("ok")
                etiqueta_resultado.pack(anchor="w", pady=(10, 0))

        def resultado_var_color(tipo):
            if tipo == "ok":
                etiqueta_resultado.config(fg=c["success"])
            elif tipo == "error":
                etiqueta_resultado.config(fg=c["danger"])
            else:
                etiqueta_resultado.config(fg=c["fg_suave"])

        boton_probar = BotonDinamico(fila_botones, "🔌 Probar conexión", None,
                                     c["card_azul"], c["card_azul_hover"], font_familia=self.fuente)
        boton_probar.pack(side="left", padx=(0, 10))

        barra_carga = ttk.Progressbar(fila_botones, orient="horizontal", mode="indeterminate", length=140)

        def probar_conexion():
            clave = entrada_clave.get().strip()
            modelo = modelo_var.get()
            if not clave:
                resultado_var.set("Escribe una clave de API antes de probar la conexión.")
                resultado_var_color("error")
                etiqueta_resultado.pack(anchor="w", pady=(10, 0))
                return
            boton_probar.config(state="disabled")
            barra_carga.pack(side="left", padx=(0, 10))
            barra_carga.start(10)
            resultado_var.set("Probando conexión con Claude...")
            resultado_var_color("neutro")
            etiqueta_resultado.pack(anchor="w", pady=(10, 0))

            def tarea():
                return api_claude.probar_conexion(clave, modelo)

            def al_terminar(resultado, error):
                boton_probar.config(state="normal")
                barra_carga.stop()
                barra_carga.pack_forget()
                if error:
                    resultado_var.set(f"✘ {self._mensaje_error_api(error)}")
                    resultado_var_color("error")
                else:
                    resultado_var.set(f"✔ ¡Conexión exitosa! Claude respondió: {resultado}")
                    resultado_var_color("ok")
                    guardar_configuracion(silencioso=True)

            self._ejecutar_en_segundo_plano(tarea, al_terminar)

        boton_probar.config(command=probar_conexion)
        BotonDinamico(fila_botones, "Guardar configuración", lambda: guardar_configuracion(False),
                      c["accent"], c["accent_hover"], font_familia=self.fuente).pack(side="left")

        tk.Label(padre, text="Modelos y costo aproximado (precios de la API de Anthropic, por millón de tokens):",
                 font=self.f(9, "bold"), bg=c["bg"], fg=c["fg_suave"]).pack(anchor="w", pady=(16, 2))
        tk.Label(
            padre,
            text="• Opus 5.5: mejor calidad, el más caro.   "
                 "• Sonnet 5.5 (recomendado): equilibrio costo/calidad (~$2 entrada / $10 salida).   "
                 "• Haiku 5.5: el más económico y rápido.\n"
                 "El uso de la API tiene costo según cuánto la uses; revisa tu consumo en "
                 "https://console.anthropic.com/",
            font=self.f(9), bg=c["bg"], fg=c["fg_suave"], wraplength=820, justify="left",
        ).pack(anchor="w")

    # ------------------------------------------------------------------
    # SECCION: Acerca de
    # ------------------------------------------------------------------
    def _render_acerca_de(self, padre):
        c = self.colores()

        tarjeta = tk.Frame(padre, bg=c["bg_card"], highlightbackground=c["border"], highlightthickness=1)
        tarjeta.pack(fill="both", expand=True)
        interior = tk.Frame(tarjeta, bg=c["bg_card"])
        interior.pack(fill="both", expand=True, padx=32, pady=30)

        tk.Label(interior, text="🧠 " + NOMBRE_APP, font=self.f(22, "bold"),
                 bg=c["bg_card"], fg=c["fg"]).pack(anchor="w")
        tk.Label(interior, text="Estudio de Código con IA", font=self.f(12),
                 bg=c["bg_card"], fg=c["fg_suave"]).pack(anchor="w", pady=(0, 18))

        tk.Label(interior, text=TEXTO_ACERCA_DE, font=self.f(11), bg=c["bg_card"], fg=c["fg"],
                 wraplength=700, justify="left").pack(anchor="w", pady=(0, 18))

        tk.Label(
            interior,
            text="Esta app usa la API de Claude (Anthropic) para generar el desglose de pasos "
                 "de tu proyecto y darte retroalimentación mientras aprendes a programar. "
                 "Funciona en Windows, macOS y Linux, usando solo la librería estándar de Python "
                 "(sin dependencias externas que instalar).",
            font=self.f(10), bg=c["bg_card"], fg=c["fg_suave"], wraplength=700, justify="left",
        ).pack(anchor="w", pady=(0, 18))

        tk.Label(interior, text="Crédito: Claude y la API de Anthropic — https://www.anthropic.com/",
                 font=self.f(10, "bold"), bg=c["bg_card"], fg=c["accent"]).pack(anchor="w")
        tk.Label(interior, text="Consigue tu propia clave de API en https://console.anthropic.com/",
                 font=self.f(9), bg=c["bg_card"], fg=c["fg_suave"]).pack(anchor="w", pady=(2, 0))

    # ------------------------------------------------------------------
    # Tema claro/oscuro
    # ------------------------------------------------------------------
    def _alternar_tema(self):
        self.tema_actual = "oscuro" if self.tema_actual == "claro" else "claro"
        self._guardar()
        self._renderizar_seccion()

    # ------------------------------------------------------------------
    # Exportar / reiniciar
    # ------------------------------------------------------------------
    def _exportar_progreso(self):
        carpeta = filedialog.askdirectory(title="Elige una carpeta para exportar tu progreso")
        if not carpeta:
            return
        carpeta = Path(carpeta)
        nombre_base = "".join(
            ch for ch in self.datos["proyecto"]["nombre"] if ch.isalnum() or ch in " _-"
        ).strip() or "proyecto"
        ruta_json = carpeta / f"{nombre_base}_progreso.json"
        ruta_txt = carpeta / f"{nombre_base}_resumen.txt"
        try:
            storage.exportar_json(self.datos, ruta_json)
            storage.exportar_resumen_txt(self.datos, ruta_txt)
        except OSError as e:
            messagebox.showerror("Error al exportar", f"No se pudo exportar: {e}")
            return
        messagebox.showinfo(
            "Exportado",
            f"Se exportaron dos archivos:\n\n{ruta_json}\n{ruta_txt}",
        )

    def _reiniciar_proyecto(self):
        respuesta = messagebox.askyesno(
            "Nuevo proyecto",
            "¿Seguro que quieres empezar un proyecto nuevo?\n\n"
            "Esto borrará el proyecto y el progreso actuales "
            "(se recomienda exportar tu progreso primero si quieres conservarlo).",
            icon="warning",
        )
        if not respuesta:
            return
        self.datos = storage.datos_vacios()
        self.datos["tema"] = self.tema_actual
        self._guardar()
        self._navegar("inicio")


def main():
    app = EstudioIAApp()
    app.mainloop()


if __name__ == "__main__":
    main()
