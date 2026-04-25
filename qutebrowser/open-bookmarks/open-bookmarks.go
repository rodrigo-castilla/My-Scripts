package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path"
	"strings"
)

/*
=================================
PROCEDURE: Open bookmarks
=================================
1º Get HomeDir
2º Mount json path
3º read json & parse
4º flat the map for input wofi
5º deploy wofi
6º get input 
7º send url's value

=================================
JSON FORMAT
=================================
---------------------------------
POC
---------------------------------

	{
		"cheatsheets": {
			"yazi": "<url_yazi>",
			"github": "<url_github>"
		},
		"ai": {
			"gemini": "<url_gemini>",
			"anthropic": {
				"opus": "<url_opus",
				"sonnet": "<url_sonnet>"
			}
		}
	}
*/

// nested Structure
type Node struct {
	URL      string
	Children map[string]*Node
}

// smart unmarshalling for nested structures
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
	return fmt.Errorf("JSON format not accepted")
}
func main() {
	// 1º
	homeDir, errHomeDir := os.UserHomeDir()
	if errHomeDir != nil {
		log.Fatalf("Error getting home dir: %v", errHomeDir)
	}
	baseJsonDir := path.Join(homeDir, ".config", "qutebrowser")
	// 2º
	jsonFile := path.Join(baseJsonDir, "bookmarks.json")

	// 3º
	rawJSON, errReading := os.ReadFile(jsonFile)
	if errReading != nil {
		log.Fatalf("Error opening json: %v", errReading)
	}

	var root Node
	if errUnmarshalling := json.Unmarshal(rawJSON, &root.Children); errUnmarshalling != nil {
		log.Fatalf("Error unmarshalling json: %v", errUnmarshalling)
	}
	/*
		for name, child := range root.Children {
			printJSON(name, child, 0)
		}
	*/

	// 4º
	var folderPaths []string
	wofiBookmarks := make(map[string]string)

	flattenJSON(root.Children, "", &folderPaths, wofiBookmarks)

	/*
	// --- COMPROBACIÓN ---
	fmt.Println("=== RUTAS DE CARPETAS ===")
	for _, folder := range folderPaths {
		fmt.Println(folder)
	}

	fmt.Println("\n=== MAPA PARA WOFI (Ruta -> URL) ===")
	for path, url := range wofiBookmarks {
		fmt.Printf("%s -> %s\n", path, url)
	}
	*/

	// 5º
	inputWofi := strings.Join(folderPaths, "\n")
	
	cmd := exec.Command("wofi", "-d", "-p", "Select bookmark:")

	cmd.Stdin = strings.NewReader(inputWofi)

	output, errWofi := cmd.Output()
	if errWofi != nil {
		log.Printf("Wofi closed without selecting anything: %v", errWofi)
		return
	}

	// 6º (Do not need to parse because is a selector, not a raw input)
	selected := strings.TrimSpace(string(output))

	if url, ok := wofiBookmarks[selected]; ok {
		// 7º
		if errOpenQute := exec.Command("qutebrowser", url).Run(); errOpenQute != nil {
			log.Fatalf("Error opening qutebrowser: %v", errOpenQute)
		}
	} else {
		fmt.Println("Selected URL does not have URL associated.")
	}
}

// CUSTOM FUNCS
func printJSON(name string, child *Node, depth int) {
	tabs := strings.Repeat("----", depth)

	if child.URL != "" {
		// is Link
		fmt.Printf("%s(FILE) %s: %s\n", tabs, name, child.URL)
	} else {
		// is Folder
		fmt.Printf("%s(FOLDER) %s\n", tabs, name)

		// recursive
		for childName, secondChild := range child.Children {
			printJSON(childName, secondChild, depth+1)
		}
	}
}

func flattenJSON(children map[string]*Node, currentPath string, folderPaths *[]string, jsonMap map[string]string) {
	for name, node := range children {
		newPath := name
		if currentPath != "" {
			newPath = currentPath + "/" + name
		}

		if node.URL != "" {
			jsonMap[newPath] = node.URL
			*folderPaths = append(*folderPaths, newPath)
		} else {
			flattenJSON(node.Children, newPath, folderPaths, jsonMap)
		}
	}
}