package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Guessing game!")
	fmt.Println("Um número aleatório será sorteado. Tente adivinhar! É um número inteiro entre 0 e 100")
	scanner := bufio.NewScanner(os.Stdin)
	guesses := []int64{}

	randomNumber := rand.Int63n(101)
	for i := range 10 {
		fmt.Println("Qual seu chute?")
		scanner.Scan()
		guess := scanner.Text()
		guess = strings.TrimSpace(guess)

		guessInt, err := strconv.ParseInt(guess, 10, 64)
		if err != nil {
			fmt.Println("O seu chute deve ser um número inteiro")
			return
		}
		guesses = append(guesses, guessInt)
		switch {
		case guessInt < randomNumber:
			fmt.Println("Você Errou! O Número sorteado é maior que: ", guessInt)
		case guessInt > randomNumber:
			fmt.Println("Você Errou! O Número sorteado é menor que: ", guessInt)
		case guessInt == randomNumber:
			if i+1 == 1 {
				fmt.Printf("Parabéns!!! Você Acertou em %d tentativa!\n", i+1)
				fmt.Println("Seus Palpites: ", guesses)
				return
			}
			fmt.Printf("Parabéns!!! Você Acertou em %d tentativas!\n", i+1)
			fmt.Println("Seus Palpites: ", guesses)
			return
		}
	}
	fmt.Println("Você NÃO Conseguiu Acertar o número sorteado :(")
	fmt.Println("O Número sorteado era: ", randomNumber)
	fmt.Println("Seus Palpites: ", guesses)
}
