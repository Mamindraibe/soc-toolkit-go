package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var motsCles = []string{"FAILED", "DENIED", "ERROR", "UNAUTHORIZED"}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: logparser <chemin du log>")
		os.Exit(1)
	}

	cheminFichier := os.Args[1]

	fichier, err := os.Open(cheminFichier)
	if err != nil {
		fmt.Printf("Erreur : impossible d'ovrir le fichier : %v\n", err)
		os.Exit(1)
	}
	defer fichier.Close()

	scanner := bufio.NewScanner(fichier)
	numeroLigne := 0
	nbAlertes := 0

	for scanner.Scan(){
		numeroLigne++
		Ligne := scanner.Text()

		if motCleTrouve, present := contientMotCle(Ligne); present{
			nbAlertes++
			fmt.Printf("[ALERTE] ligne %d (%s) : %s\n", numeroLigne, motCleTrouve, Ligne)
		}
	}

	if err := scanner.Err(); err != nil{
		fmt.Printf("Erreur pendant la lercture : %v\n",err)
		os.Exit(1)
	}

	fmt.Printf("\nAnalyse términée : %d lignes lues, %d alerte(s) trouvée(s).\n", numeroLigne, nbAlertes)
}

func contientMotCle(ligne string) (string, bool){
	ligneMajuscule := strings.ToUpper(ligne)
	for _, mot := range motsCles {
		if strings.Contains(ligneMajuscule, mot){
			return mot, true
		}
	}
	return "", false
}