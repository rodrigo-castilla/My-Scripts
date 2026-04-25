package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"strings"
)

type Node struct {
	URL      string           `json:"url,omitempty"`
	Children map[string]*Node `json:",omitempty"`
}

// Unmarshal inteligente para manejar string (URL) o Mapa (Folder)
func (n *Node) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		n.URL = s
		return nil
	}
	var m map[string]*Node
	if err := json.Unmarshal(data, &m); err == nil {
		n.Children = m
		return nil
	}
	return fmt.Errorf("formato JSON no aceptado")
}

// Marshal inteligente: si hay URL, guarda string; si hay hijos, guarda mapa
func (n *Node) MarshalJSON() ([]byte, error) {
	if n.URL != "" {
		return json.Marshal(n.URL)
	}
	return json.Marshal(n.Children)
}

func main() {
	// --- 1º y 2º: Rutas ---
	homeDir, _ := os.UserHomeDir()
	jsonFile := path.Join(homeDir, ".config", "qutebrowser", "bookmarks.json")
	
	// --- TEST: Captura de URL ---
	// En producción qutebrowser pasa QUTE_URL. Para testear, usamos un argumento o valor fijo.
	currentURL := os.Getenv("QUTE_URL")
	if currentURL == "" {
		currentURL = "https://ejemplo.com" // Valor de prueba
	}

	// --- 3º: Carga e Inicialización ---
	rawJSON, err := os.ReadFile(jsonFile)
	if err != nil || strings.TrimSpace(string(rawJSON)) == "" {
		rawJSON = []byte("{}")
		_ = os.WriteFile(jsonFile, rawJSON, 0644)
	}

	var root map[string]*Node
	if err := json.Unmarshal(rawJSON, &root); err != nil {
		root = make(map[string]*Node)
	}

	// --- 4º y 5º: Wofi (Solo carpetas) ---
	var folders []string
	getFolders(root, "", &folders)
	
	cmd := exec.Command("wofi", "-d", "-p", "Guardar en carpeta (o crear nueva):", "-e")
	cmd.Stdin = strings.NewReader(strings.Join(folders, "\n"))
	output, err := cmd.Output()
	if err != nil {
		return // Cancelado
	}

	// --- 6º y 7º: Procesar e Insertar ---
	targetPath := strings.TrimSpace(string(output))
	if targetPath == "" {
		return
	}

	// Pedir nombre para el marcador
	nameCmd := exec.Command("wofi", "-d", "-p", "Nombre del marcador:", "-e")
	nameOut, _ := nameCmd.Output()
	bookmarkName := strings.TrimSpace(string(nameOut))
	if bookmarkName == "" {
		bookmarkName = "Sin título"
	}

	// Insertar en la estructura
	insertNode(root, targetPath, bookmarkName, currentURL)

	// Guardar archivo
	newJSON, _ := json.MarshalIndent(root, "", "  ")
	os.WriteFile(jsonFile, newJSON, 0644)
	fmt.Println("Marcador guardado con éxito.")
}

// getFolders extrae solo rutas de carpetas
func getFolders(m map[string]*Node, current string, list *[]string) {
	for name, node := range m {
		if node.Children != nil {
			path := name
			if current != "" {
				path = current + "/" + name
			}
			*list = append(*list, path)
			getFolders(node.Children, path, list)
		}
	}
}

// insertNode navega/crea el camino y añade la URL final
func insertNode(root map[string]*Node, pathStr string, name string, url string) {
	parts := strings.Split(pathStr, "/")
	current := root

	for _, p := range parts {
		if _, ok := current[p]; !ok {
			current[p] = &Node{Children: make(map[string]*Node)}
		}
		// Si por error era una URL, la convertimos en carpeta
		if current[p].Children == nil {
			current[p].URL = ""
			current[p].Children = make(map[string]*Node)
		}
		current = current[p].Children
	}
	// Insertamos el marcador final
	current[name] = &Node{URL: url}
}