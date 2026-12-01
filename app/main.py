#!/usr/bin/env python3
"""
main.py
-------
Punto de entrada de la app "Estudio con IA, paso a paso".

Ejecuta con:
    python3 main.py

Requisitos: Python 3.8 o superior, con tkinter (viene incluido en la
instalacion estandar de Python en Windows y macOS; en algunas
distribuciones de Linux puede requerir el paquete del sistema
"python3-tk", pero NINGUNA libreria externa instalada con pip).
"""

import sys
import tkinter as tk
from tkinter import messagebox

from app import EstudioIAApp


def main():
    if sys.version_info < (3, 8):
        print("Esta app requiere Python 3.8 o superior.")
        sys.exit(1)

    try:
        app = EstudioIAApp()
    except tk.TclError as e:
        print("No se pudo iniciar la interfaz grafica (tkinter).")
        print("Verifica que tu instalacion de Python incluya tkinter.")
        print(f"Detalle: {e}")
        sys.exit(1)

    app.mainloop()


if __name__ == "__main__":
    main()
