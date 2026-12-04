package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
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

func makeLode(e int) bool { return e > 30 }

func addExam(nom string, cfu, note int) esame {
	lode := makeLode(note)
	return esame{Nome: nom, Cfu: cfu, Note: note, Lode: lode}
}

func main() {
	fmt.Println("Libretto")
	scanner := bufio.NewScanner(os.Stdin)
	for {
		// choix du menu
		fmt.Println("Menu: 1 ajouter · 2 afficher · 3 classement · 4 statistiques · 0 quitter")
		fmt.Printf("Entrer votre choizx: ")
		if !scanner.Scan(){
			fmt.Print("aucun donnee n'a ete ajouter reesseyer")
			return
		}
		result, err := input(scanner, "Entrer votre choizx: ")
		if err != nil {
			fmt.Print(err)
			os.Exit(1)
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
			fmt.Print("Le nom de l'exam: ")
			scanner.Scan()
			name := scanner.Text()
			// cfu
			fmt.Print("Combien de CFU (1-30)")
			scanner.Scan()
			cfu, err := strconv.Atoi(scanner.Text())
			if err != nil || cfu < 0 || cfu > 30 {
				fmt.Println("CFU invalide reasseye!")
				continue
			}
			// vote
			fmt.Print("Combien de note (18-30)")
			scanner.Scan()
			note, err := strconv.Atoi(scanner.Text())
			if err != nil || note >= 30 {
				fmt.Println("note invalide reasseye!")
				continue
			}
			// validation de l'exame
			if note >= 18 {
				libretto = append(libretto, addExam(name, cfu, note))
				fmt.Printf("Exame de %v ajoute avec succes\n", name)
			} else {
				fmt.Println("Vote trop bas l'exam n'a pas ete accepter")
			}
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
