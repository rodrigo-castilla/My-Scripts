package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

func main() {
	// Capturamos el texto de salida (stdout y stderr) del comando
	outputCmd, _ := exec.Command("otd", "listpresets").CombinedOutput()

	// Verificamos si la salida contiene el texto de uso (panel de ayuda)
	if strings.Contains(string(outputCmd), "Usage:\n  otd [command] [options]") {
		fmt.Printf("================================= Invalid param ================================= \n%s\n", string(outputCmd))
	} else {
		// Call wofi with listed presets
		cmdWofi := exec.Command("wofi", "-d", string(outputCmd))
		cmdWofi.Stdin = strings.NewReader(string(outputCmd))
		outWofi, errWofi := cmdWofi.Output()
		if errWofi != nil {
			log.Printf("Error ocurred with wofi: %v", errWofi)
			return
		}

		selection := strings.TrimSpace(string(outWofi))
		
		cmdChangePreset := exec.Command("otd", "applypreset", selection)
		
		if errChangingPreset := cmdChangePreset.Run(); errChangingPreset != nil {
			log.Fatalf("Error changing preset: %v", errChangingPreset)
		}
		os.Exit(0)
	}
}
