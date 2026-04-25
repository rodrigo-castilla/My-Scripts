package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	// 1. Abrimos wofi para pedir el nombre del archivo
	// Usamos --lines 0 para ocultar la lista y que funcione como una caja de texto pura
// Añadimos --height y --width para obligar a Wofi a encogerse al tamaño de una sola caja de texto
	cmdWofi := exec.Command("wofi", "--show", "dmenu", "-p", "Create a scratch file:", "--height", "50", "--width", "400")
	var outWofi bytes.Buffer
	cmdWofi.Stdout = &outWofi

	// Ejecutamos wofi y esperamos a que el usuario escriba algo y presione Enter
	errWofi := cmdWofi.Run()
	if errWofi != nil {
		log.Printf("Operación cancelada o error en wofi: %v\n", errWofi)
		return
	}

	// Limpiamos los saltos de línea de la salida de wofi
	fileName := strings.TrimSpace(outWofi.String())
	if fileName == "" {
		fmt.Println("No se introdujo ningún nombre. Saliendo...")
		return
	}

	// 2. Validación estricta del nombre
	// Expresión regular: solo permite letras (a-z, A-Z), números (0-9), puntos, guiones y guiones bajos.
	// Nada de barras, espacios o comillas.
	validPattern := regexp.MustCompile(`^[a-zA-Z0-9\.\-_]+$`)
	if !validPattern.MatchString(fileName) {
		log.Fatalf("Error: Nombre inválido. Solo se permiten caracteres alfanuméricos, '.', '-' y '_'.")
	}

	// 3. Generamos la ruta en el directorio temporal (/tmp)
	tempDir := os.TempDir()
	filePath := filepath.Join(tempDir, fileName)

	// 4. Creamos el archivo físico vacío en el disco (en este caso, en la RAM vía tmpfs)
	file, errCreate := os.Create(filePath)
	if errCreate != nil {
		log.Fatalf("Error al crear el archivo scratch: %v\n", errCreate)
	}
	file.Close() // Cerramos el archivo desde Go, ya que lo va a usar Code

	fmt.Printf("Scratch file creado en: %s\n", filePath)

	// 5. Abrimos Code y esperamos (--wait)
	// El script se pausará en esta línea hasta que cierres la pestaña en VS Code.
	cmdCode := exec.Command("code", "--wait", "--disable-workspace-trust", filePath)
	if errCode := cmdCode.Run(); errCode != nil {
		log.Fatalf("Error al ejecutar Code: %v\n", errCode)
	}

	// 6. Limpieza final: una vez cerrada la pestaña, borramos el archivo
	errRemove := os.Remove(filePath)
	if errRemove != nil {
		log.Fatalf("Error al intentar borrar el archivo: %v\n", errRemove)
	}

	fmt.Printf("El archivo %s se ha borrado correctamente.\n", filePath)
}