#!/bin/bash

# Archivo temporal donde yazi guardará la ruta que elijas
TMP_FILE=$(mktemp)

# Comando de VS Code
VSCODE_CMD="code --title \"scratchpad\" --user-data-dir=\"$HOME/.config/vscode-agenda-data\""

# Abrimos yazi en modo "selector" (--chooser-file). 
# Le decimos que empiece en tu HOME.
yazi "$HOME" --chooser-file="$TMP_FILE"

# Verificamos si realmente elegiste un archivo (si no le diste a ESC)
if [ -s "$TMP_FILE" ]; then
    # Leemos la ruta exacta del archivo elegido
    ARCHIVO_ELEGIDO=$(cat "$TMP_FILE")

    # Se lo pasamos a Hyprland para que lance VS Code
    hyprctl dispatch exec "[float; size 1020 800] $VSCODE_CMD \"$ARCHIVO_ELEGIDO\""
fi

# Limpiamos el archivo temporal
rm -f "$TMP_FILEs/scdgcgg