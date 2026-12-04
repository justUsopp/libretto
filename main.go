package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type esame struct {
	Nome string
	Cfu  int
	Note int
	Lode bool
}

var libretto []esame

func input(scanner *bufio.Scanner, texte string) (string, error) {
	fmt.Print(texte)
	if !scanner.Scan() {
		err := fmt.Errorf("aucun donnee n'a ete ajouter reesseyer")
		return "", err
	}
	return scanner.Text(), nil
}

func askLode(e int) bool { return e == 30 }

func addExam(nom string, cfu, note int, lode bool) esame {
	return esame{Nome: nom, Cfu: cfu, Note: note, Lode: lode}
}

func convtext(scanner *bufio.Scanner, v *int, texte, texteError string, minimo, massimo int) {
	for {
		result, err := input(scanner, texte)
		if err != nil {
			fmt.Print(err)
			os.Exit(0)
		}
		*v, err = strconv.Atoi(result)
		if err != nil || !(*v >= minimo && *v <= massimo) {
			fmt.Println(texteError)
			continue
		}
		break
	}
}

func main() {
	fmt.Println("Libretto")
	scanner := bufio.NewScanner(os.Stdin)
	for {
		// choix du menu
		fmt.Println("Menu: 1 ajouter · 2 afficher · 3 classement · 4 statistiques · 0 quitter")
		result, err := input(scanner, "Entrer votre choix: ")
		if err != nil {
			fmt.Print(err)
			os.Exit(0)
		}
		choice, err := strconv.Atoi(result)
		if err != nil || choice < 0 || choice > 4 {
			fmt.Println("choice invalide reassaye")
			continue
		}

		// tableau des actions
		switch choice {
		// quitter le programme
		case 0:
			return
		// ajouter un exam
		case 1:
			// nom
			name, err := input(scanner, "Le nom de l'exam: ")
			if err != nil {
				fmt.Print(err)
				os.Exit(0)
			}
			// cfu
			var cfu int
			convtext(scanner, &cfu, "Entrer votre cfu: ", "Il faut un entier entre 1 et 30", 1, 30)
			// vote
			var note int
			convtext(scanner, &note, "Entrer votre note: ", "il faut un entier entre 18-30", 18, 30)
			// validation de l'exame
			var lode bool
			if askLode(note) {
			boucle:
				for {
					result, err := input(scanner, "Lode? oui/non")
					if err != nil {
						fmt.Println(err)
						os.Exit(0)
					}
					switch strings.ToUpper(result) {
					case "OUI":
						lode = true
						break boucle
					case "NON":
						lode = false
						break boucle
					default:
						fmt.Println("Repons par oui ou par non")
					}
				}
			}
			libretto = append(libretto, addExam(name, cfu, note, lode))
			fmt.Printf("Exame de %v ajoute avec succes\n", name)
			continue
		case 2:
			for i, e := range libretto {
				fmt.Printf(">%v\n", i+1)
				fmt.Printf("Nom de l'examen : %v\n", e.Nome)
				fmt.Printf("CFU : %v\n", e.Cfu)
				fmt.Printf("Note (18-30) : %v\n", e.Note)
				if e.Lode {
					fmt.Printf("t'as pris le lode\n")
				}
			}
			continue
		case 3:
			break
		case 4:
			break
		}

	}
}
