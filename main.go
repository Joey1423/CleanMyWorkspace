package main

import (
	"fmt"
	"cleanmyworkspace/Clean"
)

// Génère le "souk" sans dépendance externe
func GenerateWorkspace() *[][]*string {
	items := []string{
		"Emballage de fast-food", "Mouchoir en papier", "Canette de soda",
		"Paquet de confiserie", "Goblet", "Papier de brouillon",
		"Reste de nuggets", "Emballage de sandwich",
	}
	rows, cols := 25, 40
	ws := make([][]*string, rows)
	for i := 0; i < rows; i++ {
		ws[i] = make([]*string, cols)
		for j := 0; j < cols; j++ {
			if (i*j+j)%3 == 0 {
				v := items[(i+j)%len(items)]
				ws[i][j] = &v
			}
		}
	}
	return &ws
}

func printWorkspace(ws *[][]*string) {
	for _, row := range *ws {
		fmt.Print("|")
		for _, cell := range row {
			if cell == nil {
				fmt.Print("nil|")
			} else {
				fmt.Print(*cell + "|")
			}
		}
		fmt.Println()
	}
}

func main() {
	ws := GenerateWorkspace()

	fmt.Println("---- AVANT ----")
	printWorkspace(ws)

	Clean.CleanWorkSpace(ws)
	fmt.Println("---- APRÈS ----")
	printWorkspace(ws)
}