package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	// 1. Obtenemos la ruta de tu carpeta personal (/home/tuusuario)
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Error obteniendo el directorio home:", err)
		return
	}

	// 2. Definimos las rutas exactas
	srcDir := filepath.Join(homeDir, ".local", "src")
	binDir := filepath.Join(homeDir, ".local", "bin")

	// 3. Leemos todo el contenido de la carpeta src de golpe (muy rápido)
	entradas, err := os.ReadDir(srcDir)
	if err != nil {
		fmt.Println("Error leyendo la carpeta src:", err)
		return
	}

	// 4. Recorremos cada elemento encontrado
	for _, entrada := range entradas {
		// Ignoramos subcarpetas, solo queremos archivos
		if !entrada.IsDir() {
			
			// Ruta original completa (ej. /home/user/.local/src/script.py)
			oldPath := filepath.Join(srcDir, entrada.Name())
			
			// Extraemos el nombre original (ej. script.py)
			originalName := entrada.Name()
			
			// Extraemos la extensión (ej. .py)
			ext := filepath.Ext(originalName)
			
			// Le quitamos la extensión al nombre (ej. script)
			nameNoExt := strings.TrimSuffix(originalName, ext)
			
			// Creamos la ruta de destino (ej. /home/user/.local/bin/script)
			newPath := filepath.Join(binDir, nameNoExt)
			
			// Borramos el archivo en binDir si ya existía (equivalente al -f de ln)
			os.Remove(newPath)
			
			// Creamos el enlace simbólico usando la función nativa del sistema operativo
			err = os.Symlink(oldPath, newPath)
			if err != nil {
				fmt.Printf("Error al enlazar %s: %v\n", originalName, err)
			}
		}
	}
	fmt.Println("Sincronización de enlaces simbólicos completada a máxima velocidad.")
}