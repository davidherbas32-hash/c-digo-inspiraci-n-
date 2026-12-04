// app.js — Código Inspiración
// Frontend vanilla (sin frameworks): habla con el backend en Go vía fetch()
// a la API JSON bajo /api/. Todo en español.

(function () {
  "use strict";

  const estado = {
    proyecto: null,
    pasos: [],
    pasoActual: 1,
    tema: "claro",
    claveConfigurada: false,
    modelo: "",
    lenguajes: [],
    modelosDisponibles: [],
  };

  // --- editor de código (Monaco) para "Ejecutar código" -----------------

  // Lenguajes que el backend sabe ejecutar y su identificador de lenguaje
  // de Monaco (para el resaltado de sintaxis).
  const LENGUAJES_EJECUTABLES = {
    Python: "python",
    JavaScript: "javascript",
    "C++": "cpp",
    Java: "java",
    "C#": "csharp",
  };

  let promesaMonaco = null;
  let editorCodigo = null;

  // cargarMonaco() carga una sola vez el editor Monaco (motor de VS Code),
  // servido localmente desde /vendor/monaco/vs — sin red, sin CDN — para
  // que el .exe siga siendo autocontenido.
  function cargarMonaco() {
    if (promesaMonaco) return promesaMonaco;
    promesaMonaco = new Promise((resolve, reject) => {
      if (window.monaco) {
        resolve(window.monaco);
        return;
      }
      if (!window.require || !window.require.config) {
        reject(new Error("No se encontró el cargador del editor de código."));
        return;
      }
      window.require.config({ paths: { vs: "/vendor/monaco/vs" } });
      window.require(["vs/editor/editor.main"], () => resolve(window.monaco), reject);
    });
    return promesaMonaco;
  }

  function destruirEditorCodigo() {
    if (editorCodigo) {
      editorCodigo.dispose();
      editorCodigo = null;
    }
  }

  async function crearEditorCodigo(lenguajeInicial) {
    const contenedor = document.getElementById("editor-codigo-monaco");
    if (!contenedor) return;
    try {
      const monaco = await cargarMonaco();
      // Puede que el contenedor ya no exista si el usuario navegó mientras
      // el editor cargaba.
      if (!document.getElementById("editor-codigo-monaco")) return;
      destruirEditorCodigo();
      editorCodigo = monaco.editor.create(contenedor, {
        value: "",
        language: LENGUAJES_EJECUTABLES[lenguajeInicial] || "python",
        theme: estado.tema === "oscuro" ? "vs-dark" : "vs",
        fontSize: 13,
        fontFamily: "SFMono-Regular, Consolas, 'Liberation Mono', Menlo, Monaco, monospace",
        minimap: { enabled: false },
        automaticLayout: true,
        scrollBeyondLastLine: false,
        wordWrap: "on",
      });
    } catch (e) {
      contenedor.textContent = "No se pudo cargar el editor de código: " + e.message;
    }
  }

  // --- utilidades de red ---------------------------------------------

  async function api(metodo, ruta, cuerpo) {
    const opciones = { method: metodo, headers: {} };
    if (cuerpo !== undefined) {
      opciones.headers["Content-Type"] = "application/json";
      opciones.body = JSON.stringify(cuerpo);
    }
    const respuesta = await fetch(ruta, opciones);
    let datos = null;
    try {
      datos = await respuesta.json();
    } catch (e) {
      datos = null;
    }
    if (!respuesta.ok) {
      const mensaje = (datos && datos.error) || `Error ${respuesta.status}`;
      throw new Error(mensaje);
    }
    return datos;
  }

  // --- latido: avisa que la ventana sigue abierta ----------------------

  function iniciarLatido() {
    const enviar = () => fetch("/api/latido", { method: "POST" }).catch(() => {});
    enviar();
    setInterval(enviar, 4000);
  }

  // --- navegación entre secciones --------------------------------------

  function mostrarSeccion(nombre) {
    document.querySelectorAll(".seccion").forEach((el) => el.classList.remove("activa"));
    document.querySelectorAll(".menu-item").forEach((el) => el.classList.remove("activo"));
    const seccion = document.getElementById("seccion-" + nombre);
    const boton = document.querySelector(`.menu-item[data-seccion="${nombre}"]`);
    if (seccion) seccion.classList.add("activa");
    if (boton) boton.classList.add("activo");
    if (nombre === "progreso") renderizarProgreso();
    if (nombre === "plan") renderizarPlan();
  }

  function configurarNavegacion() {
    document.querySelectorAll(".menu-item").forEach((boton) => {
      boton.addEventListener("click", () => mostrarSeccion(boton.dataset.seccion));
    });
  }

  // --- tema claro/oscuro -------------------------------------------------

  function aplicarTema(tema) {
    estado.tema = tema;
    document.body.dataset.tema = tema;
    const btn = document.getElementById("btn-tema");
    btn.textContent = tema === "oscuro" ? "Tema claro" : "Tema oscuro";
    if (window.monaco) {
      window.monaco.editor.setTheme(tema === "oscuro" ? "vs-dark" : "vs");
    }
  }

  function configurarTema() {
    document.getElementById("btn-tema").addEventListener("click", async () => {
      const nuevo = estado.tema === "oscuro" ? "claro" : "oscuro";
      aplicarTema(nuevo);
      try {
        await api("POST", "/api/tema", { tema: nuevo });
      } catch (e) {
        /* el tema ya se aplicó visualmente; si falla el guardado no es grave */
      }
    });
  }

  // --- ticket superior ----------------------------------------------------

  function renderizarTicket() {
    document.getElementById("ticket-proyecto").textContent = estado.proyecto && estado.proyecto.nombre
      ? estado.proyecto.nombre : "Sin proyecto";
    document.getElementById("ticket-lenguaje").textContent = estado.proyecto && estado.proyecto.lenguaje
      ? estado.proyecto.lenguaje : "—";

    const total = estado.pasos.length;
    const completados = estado.pasos.filter((p) => p.completado).length;
    const pasoVisible = total > 0 ? Math.min(estado.pasoActual, total) : 0;
    document.getElementById("ticket-paso").textContent = total > 0
      ? `Paso ${pasoVisible} de ${total}` : "Paso 0 de 0";

    const porcentaje = total > 0 ? Math.round((completados / total) * 100) : 0;
    document.getElementById("barra-progreso-relleno").style.width = porcentaje + "%";
  }

  // --- sección Proyecto -----------------------------------------------

  function renderizarProyectoForm() {
    if (estado.proyecto) {
      document.getElementById("input-nombre").value = estado.proyecto.nombre || "";
      document.getElementById("input-descripcion").value = estado.proyecto.descripcion || "";
      document.getElementById("input-lenguaje").value = estado.proyecto.lenguaje || "Python";
    }
  }

  function configurarProyecto() {
    document.getElementById("btn-guardar-proyecto").addEventListener("click", async (ev) => {
      const boton = ev.currentTarget;
      const nombre = document.getElementById("input-nombre").value.trim();
      const descripcion = document.getElementById("input-descripcion").value.trim();
      const lenguaje = document.getElementById("input-lenguaje").value;
      if (!nombre) {
        alert("Ponle un nombre a tu proyecto.");
        return;
      }
      boton.disabled = true;
      try {
        const p = await api("POST", "/api/proyecto", { nombre, descripcion, lenguaje });
        estado.proyecto = p;
        renderizarTicket();
        mostrarSeccion("plan");
      } catch (e) {
        alert("No se pudo guardar el proyecto: " + e.message);
      } finally {
        boton.disabled = false;
      }
    });
  }

  // --- sección Plan de pasos --------------------------------------------

  function mensajePlan(texto, tipo) {
    const el = document.getElementById("mensaje-plan");
    el.textContent = texto;
    el.className = "mensaje " + (tipo || "info");
    el.classList.remove("oculto");
  }

  function renderizarPlan() {
    const contenedor = document.getElementById("lista-plan");
    contenedor.innerHTML = "";
    estado.pasos.forEach((paso) => {
      const div = document.createElement("div");
      div.className = "tarjeta-paso" + (paso.completado ? " completado" : "");
      div.innerHTML = `
        <div class="tarjeta-paso-encabezado">
          <span class="tarjeta-paso-numero">Paso ${paso.numero}</span>
          <span class="tarjeta-paso-estado">${paso.completado ? "✓" : "○"}</span>
        </div>
        <h3 class="tarjeta-paso-titulo">${escaparHTML(paso.titulo)}</h3>
        <p class="tarjeta-paso-descripcion">${escaparHTML(paso.descripcion || "")}</p>
      `;
      contenedor.appendChild(div);
    });
  }

  function configurarPlan() {
    document.getElementById("btn-mostrar-manual").addEventListener("click", () => {
      document.getElementById("caja-manual").classList.toggle("oculto");
    });

    document.getElementById("btn-generar-plan").addEventListener("click", async (ev) => {
      const boton = ev.currentTarget;
      if (!estado.proyecto || !estado.proyecto.nombre) {
        mensajePlan("Primero describe tu proyecto en la sección Proyecto.", "error");
        mostrarSeccion("proyecto");
        return;
      }
      if (!estado.claveConfigurada) {
        mensajePlan("No tienes una clave de API configurada. Ve a Configuración, o pega el plan manualmente.", "error");
        return;
      }
      boton.disabled = true;
      boton.classList.add("cargando");
      mensajePlan("Generando plan con Claude... puede tardar unos segundos.", "info");
      try {
        const r = await api("POST", "/api/plan/generar", {});
        estado.pasos = r.pasos;
        estado.pasoActual = 1;
        mensajePlan("Plan generado. ¡Ya puedes ir a Progreso!", "exito");
        renderizarPlan();
        renderizarTicket();
      } catch (e) {
        mensajePlan("No se pudo generar el plan: " + e.message, "error");
      } finally {
        boton.disabled = false;
        boton.classList.remove("cargando");
      }
    });

    document.getElementById("btn-guardar-plan-manual").addEventListener("click", async (ev) => {
      const boton = ev.currentTarget;
      const texto = document.getElementById("input-plan-manual").value;
      if (!texto.trim()) {
        mensajePlan("Pega al menos una línea con un paso.", "error");
        return;
      }
      boton.disabled = true;
      try {
        const r = await api("POST", "/api/plan/manual", { texto });
        estado.pasos = r.pasos;
        estado.pasoActual = 1;
        mensajePlan("Plan guardado. ¡Ya puedes ir a Progreso!", "exito");
        renderizarPlan();
        renderizarTicket();
      } catch (e) {
        mensajePlan("No se pudo guardar el plan: " + e.message, "error");
      } finally {
        boton.disabled = false;
      }
    });
  }

  // --- sección Progreso --------------------------------------------------

  function renderizarProgreso() {
    const vacio = document.getElementById("progreso-vacio");
    const contenido = document.getElementById("progreso-contenido");
    // El editor Monaco vive dentro de #progreso-contenido; hay que
    // destruirlo antes de reemplazar ese HTML o quedaría huérfano.
    destruirEditorCodigo();
    if (!estado.pasos.length) {
      vacio.classList.remove("oculto");
      contenido.innerHTML = "";
      return;
    }
    vacio.classList.add("oculto");

    const total = estado.pasos.length;
    const actualNum = Math.min(estado.pasoActual, total);
    const pasoActivo = estado.pasos.find((p) => p.numero === actualNum);

    let html = "";
    if (pasoActivo) {
      const lenguajeProyecto = estado.proyecto && estado.proyecto.lenguaje;
      const lenguajePorDefecto = LENGUAJES_EJECUTABLES[lenguajeProyecto] ? lenguajeProyecto : "Python";
      const opcionesLenguaje = Object.keys(LENGUAJES_EJECUTABLES).map((l) =>
        `<option value="${l}"${l === lenguajePorDefecto ? " selected" : ""}>${l}</option>`
      ).join("");
      html += `
        <div class="tarjeta-paso-activo">
          <span class="etiqueta-paso-numero">Paso ${pasoActivo.numero} de ${total}</span>
          <h2>${escaparHTML(pasoActivo.titulo)}</h2>
          <p>${escaparHTML(pasoActivo.descripcion || "")}</p>
          ${pasoActivo.criterio_completado ? `<div class="criterio"><strong>¿Cuándo está listo?</strong> ${escaparHTML(pasoActivo.criterio_completado)}</div>` : ""}
          <label>Tus notas para este paso
            <textarea id="input-nota-paso" rows="5" placeholder="Escribe aquí tus notas sobre este paso...">${escaparHTML(pasoActivo.nota || "")}</textarea>
          </label>
          <div class="fila-botones">
            <button class="btn btn-secundario" id="btn-pedir-pista">Pedir una pista</button>
            <button class="btn btn-secundario" id="btn-revisar-trabajo">Revisar mi trabajo</button>
            <button class="btn btn-primario" id="btn-completar-paso">Marcar como completado</button>
          </div>
          <div id="respuesta-ia" class="respuesta-ia oculto"></div>

          <div class="bloque-ejecutar">
            <div class="bloque-ejecutar-encabezado">
              <h3>Ejecutar código</h3>
              <select id="input-lenguaje-ejecutar" class="select-codigo">${opcionesLenguaje}</select>
            </div>
            <p class="nota-ejecucion-local">
              El código se ejecuta directamente en esta computadora, con tus propios permisos
              — igual que si lo corrieras desde tu propia terminal. No hay aislamiento ni
              sandboxing adicional: evita ejecutar código en el que no confíes.
            </p>
            <div id="editor-codigo-monaco" class="editor-codigo-monaco"></div>
            <div class="fila-botones">
              <button class="btn btn-primario" id="btn-ejecutar-codigo">Ejecutar</button>
            </div>
            <div id="consola-salida" class="consola-salida oculto">
              <div class="consola-salida-cabecera" id="consola-salida-estado">—</div>
              <pre id="consola-salida-stdout" class="consola-salida-bloque"></pre>
              <pre id="consola-salida-stderr" class="consola-salida-bloque consola-salida-stderr"></pre>
            </div>
          </div>
        </div>
      `;
    }

    html += `<div class="grilla-tarjetas">` + estado.pasos.map((paso) => {
      const bloqueado = paso.numero > estado.pasoActual && !paso.completado;
      const clases = "tarjeta-paso" + (paso.completado ? " completado" : "") + (bloqueado ? " bloqueado" : "");
      return `
        <div class="${clases}">
          <div class="tarjeta-paso-encabezado">
            <span class="tarjeta-paso-numero">Paso ${paso.numero}</span>
            <span class="tarjeta-paso-estado">${paso.completado ? "✓" : bloqueado ? "🔒" : "○"}</span>
          </div>
          <h3 class="tarjeta-paso-titulo">${escaparHTML(paso.titulo)}</h3>
          <p class="tarjeta-paso-descripcion">${escaparHTML(paso.descripcion || "")}</p>
        </div>
      `;
    }).join("") + `</div>`;

    contenido.innerHTML = html;

    if (pasoActivo) {
      document.getElementById("btn-pedir-pista").addEventListener("click", () => pedirPista(pasoActivo.numero));
      document.getElementById("btn-revisar-trabajo").addEventListener("click", () => revisarTrabajo(pasoActivo.numero));
      document.getElementById("btn-completar-paso").addEventListener("click", () => completarPaso(pasoActivo.numero));
      document.getElementById("btn-ejecutar-codigo").addEventListener("click", ejecutarCodigo);

      const lenguajeProyecto = estado.proyecto && estado.proyecto.lenguaje;
      const lenguajePorDefecto = LENGUAJES_EJECUTABLES[lenguajeProyecto] ? lenguajeProyecto : "Python";
      crearEditorCodigo(lenguajePorDefecto);
      document.getElementById("input-lenguaje-ejecutar").addEventListener("change", (ev) => {
        if (editorCodigo && window.monaco) {
          const lenguajeMonaco = LENGUAJES_EJECUTABLES[ev.target.value] || "plaintext";
          window.monaco.editor.setModelLanguage(editorCodigo.getModel(), lenguajeMonaco);
        }
      });
    }
  }

  // --- ejecutar código ----------------------------------------------------

  async function ejecutarCodigo() {
    const boton = document.getElementById("btn-ejecutar-codigo");
    const lenguaje = document.getElementById("input-lenguaje-ejecutar").value;
    const consola = document.getElementById("consola-salida");
    const estadoEl = document.getElementById("consola-salida-estado");
    const stdoutEl = document.getElementById("consola-salida-stdout");
    const stderrEl = document.getElementById("consola-salida-stderr");
    const codigo = editorCodigo ? editorCodigo.getValue() : "";

    if (!codigo.trim()) {
      alert("Escribe algo de código en el editor antes de ejecutar.");
      return;
    }

    boton.disabled = true;
    boton.classList.add("cargando");
    consola.classList.remove("oculto");
    estadoEl.textContent = "Ejecutando " + lenguaje + "...";
    stdoutEl.textContent = "";
    stderrEl.textContent = "";

    try {
      const r = await api("POST", "/api/ejecutar", { lenguaje, codigo });
      stdoutEl.textContent = r.stdout || "";
      stderrEl.textContent = r.stderr || "";
      estadoEl.textContent = r.tiempo_agotado
        ? "Tiempo de ejecución agotado"
        : `Proceso terminado · código de salida ${r.codigo_salida}`;
    } catch (e) {
      estadoEl.textContent = "No se pudo ejecutar el código";
      stderrEl.textContent = e.message;
    } finally {
      boton.disabled = false;
      boton.classList.remove("cargando");
    }
  }

  function mostrarRespuestaIA(texto, cargando) {
    const el = document.getElementById("respuesta-ia");
    if (!el) return;
    el.classList.remove("oculto");
    el.textContent = texto;
    el.classList.toggle("cargando", !!cargando);
  }

  async function notaActual() {
    const campo = document.getElementById("input-nota-paso");
    return campo ? campo.value : "";
  }

  async function pedirPista(numero) {
    const boton = document.getElementById("btn-pedir-pista");
    boton.disabled = true;
    mostrarRespuestaIA("Pensando una pista...", true);
    try {
      const nota = await notaActual();
      const r = await api("POST", `/api/paso/${numero}/pista`, { nota });
      mostrarRespuestaIA("Pista: " + r.pista, false);
    } catch (e) {
      mostrarRespuestaIA("No se pudo obtener la pista: " + e.message, false);
    } finally {
      boton.disabled = false;
    }
  }

  async function revisarTrabajo(numero) {
    const boton = document.getElementById("btn-revisar-trabajo");
    boton.disabled = true;
    mostrarRespuestaIA("Revisando tu trabajo...", true);
    try {
      const nota = await notaActual();
      const r = await api("POST", `/api/paso/${numero}/revisar`, { nota });
      mostrarRespuestaIA("Revisión: " + r.retroalimentacion, false);
    } catch (e) {
      mostrarRespuestaIA("No se pudo revisar el trabajo: " + e.message, false);
    } finally {
      boton.disabled = false;
    }
  }

  async function completarPaso(numero) {
    const boton = document.getElementById("btn-completar-paso");
    boton.disabled = true;
    try {
      const r = await api("POST", `/api/paso/${numero}/completar`, {});
      estado.pasoActual = r.paso_actual;
      const paso = estado.pasos.find((p) => p.numero === numero);
      if (paso) paso.completado = true;
      renderizarTicket();
      renderizarProgreso();
    } catch (e) {
      alert("No se pudo marcar el paso como completado: " + e.message);
    } finally {
      boton.disabled = false;
    }
  }

  // --- sección Configuración --------------------------------------------

  function renderizarConfigForm() {
    const selector = document.getElementById("input-modelo");
    selector.innerHTML = "";
    estado.modelosDisponibles.forEach((m) => {
      const opcion = document.createElement("option");
      opcion.value = m.id;
      opcion.textContent = m.etiqueta;
      opcion.title = m.descripcion;
      selector.appendChild(opcion);
    });
    selector.value = estado.modelo;

    const estadoClave = document.getElementById("estado-clave");
    estadoClave.textContent = estado.claveConfigurada
      ? "Ya tienes una clave de API guardada. Si dejas el campo vacío y guardas, se conserva la clave actual."
      : "Todavía no has configurado una clave de API de Anthropic.";
  }

  function mensajeConfig(texto, tipo) {
    const el = document.getElementById("mensaje-config");
    el.textContent = texto;
    el.className = "mensaje " + (tipo || "info");
    el.classList.remove("oculto");
  }

  function configurarConfiguracion() {
    document.getElementById("btn-mostrar-clave").addEventListener("click", () => {
      const campo = document.getElementById("input-clave-api");
      campo.type = campo.type === "password" ? "text" : "password";
    });

    document.getElementById("btn-guardar-config").addEventListener("click", async (ev) => {
      const boton = ev.currentTarget;
      const clave_api = document.getElementById("input-clave-api").value.trim();
      const modelo = document.getElementById("input-modelo").value;
      boton.disabled = true;
      try {
        const r = await api("POST", "/api/config", { clave_api, modelo });
        estado.claveConfigurada = r.clave_configurada;
        estado.modelo = r.modelo;
        document.getElementById("input-clave-api").value = "";
        renderizarConfigForm();
        mensajeConfig("Configuración guardada.", "exito");
      } catch (e) {
        mensajeConfig("No se pudo guardar: " + e.message, "error");
      } finally {
        boton.disabled = false;
      }
    });

    document.getElementById("btn-probar-conexion").addEventListener("click", async (ev) => {
      const boton = ev.currentTarget;
      const clave_api = document.getElementById("input-clave-api").value.trim();
      const modelo = document.getElementById("input-modelo").value;
      boton.disabled = true;
      boton.classList.add("cargando");
      mensajeConfig("Probando conexión con la API de Anthropic...", "info");
      try {
        const r = await api("POST", "/api/config/probar", { clave_api, modelo });
        mensajeConfig("Conexión exitosa. Respuesta: " + r.respuesta, "exito");
      } catch (e) {
        mensajeConfig(e.message, "error");
      } finally {
        boton.disabled = false;
        boton.classList.remove("cargando");
      }
    });
  }

  // --- utilidades -----------------------------------------------------

  function escaparHTML(texto) {
    const div = document.createElement("div");
    div.textContent = texto == null ? "" : String(texto);
    return div.innerHTML;
  }

  // --- carga inicial -----------------------------------------------------

  async function cargarEstado() {
    const [datosEstado, datosConfig] = await Promise.all([
      api("GET", "/api/estado"),
      api("GET", "/api/config"),
    ]);
    estado.proyecto = datosEstado.proyecto;
    estado.pasos = datosEstado.pasos || [];
    estado.pasoActual = datosEstado.paso_actual || 1;
    estado.lenguajes = datosEstado.lenguajes_validos || [];
    estado.modelo = datosConfig.modelo;
    estado.claveConfigurada = datosConfig.clave_configurada;
    estado.modelosDisponibles = datosConfig.modelos_disponibles || [];

    aplicarTema(datosEstado.tema || "claro");
    renderizarTicket();
    renderizarProyectoForm();
    renderizarPlan();
    renderizarConfigForm();
  }

  document.addEventListener("DOMContentLoaded", async () => {
    configurarNavegacion();
    configurarTema();
    configurarProyecto();
    configurarPlan();
    configurarConfiguracion();
    iniciarLatido();
    try {
      await cargarEstado();
    } catch (e) {
      console.error("No se pudo cargar el estado inicial:", e);
    }
  });
})();
