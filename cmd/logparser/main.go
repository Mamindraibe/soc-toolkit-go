// Command logparser est le premier outil de la boîte à outils SOC.
// Objectif final : lire un fichier de log (ex: export Wazuh/GLPI) et en
// extraire les lignes suspectes selon des règles simples.
//
// Pour l'instant : juste un point de départ pour apprendre la structure
// d'un programme Go en ligne de commande.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("logparser v0.1 — outil SOC en construction")

	if len(os.Args) < 2 {
		fmt.Println("Usage: logparser <chemin_du_fichier_log>")
		os.Exit(1)
	}

	fmt.Printf("Fichier reçu : %s (le vrai parsing arrive dans la prochaine étape)\n", os.Args[1])
}
