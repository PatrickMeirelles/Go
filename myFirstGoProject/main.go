package main

import (
	"fmt"
	"myFirstGoProject/pacote"
	// Não é possível importar pacotes internos diretamente
	// porque eles são restritos ao pacote pai e seus subpacotes mas não a pacotes externos.
	// "myFirstGoProject/pacote/internal/foo"
)

func main() {
	fmt.Println("hello, world")
	fmt.Println(pacote.Bar)
	pacote.PrintMinha()
	quociente, resto := dividir(10, 3)
	fmt.Printf("10 dividido por 3 é %d com resto %d\n", quociente, resto)
	valor1, valor2 := multiplicar(7, 4)
	fmt.Printf("Resultado da multiplicação é %d e o segundo valor é %d\n", valor1, valor2)
	somar5 := somar(5)
	resultado := somar5(3)
	fmt.Printf("5 + 3 = %d\n", resultado)
	total := somarMais(1, 2, 3, 4, 5)
	fmt.Printf("A soma de 1 a 5 é %d\n", total)
	fmt.Println(somarMaisRange())
}

// a função foo é privada porque começa com letra minúscula
func foo() {
	fmt.Println("This is foo private function because it starts with a lowercase letter")
}

// a função Foo é pública porque começa com letra maiúscula
func Foo() {
	fmt.Println("This is Foo public function because it starts with an uppercase letter")
}

// ou posso fazer func dividir(a int, b int)
func dividir(a, b int) (int, int) {
	quociente := a / b
	resto := a % b
	return quociente, resto
}

// Short syntax:
// Somente dentro de funções podemos usar a sintaxe curta de declaração de variáveis
// := declara e inicializa variáveis
// = atribui valores a variáveis já declaradas

func multiplicar(a, b int) (valor1 int, valor2 int) {
	valor1 = a*b + 1
	valor2 = a*b - 1
	return valor1, valor2
}

// Isso é uma Higher-Order Function em Go
// Higher-Order Function é uma função que retorna outra função ou que recebe uma função como argumento
// Nesse caso, a função somar retorna outra função que recebe um inteiro e retorna um inteiro
func somar(a int) func(int) int {
	// Isso é uma closure em Go
	// closure é uma função que "lembra" do contexto onde foi criada
	// Nesse caso, a função retornada "lembra" do valor de 'a'
	// Então, quando chamamos a função retornada com um valor 'b', ela pode acessar 'a'
	// e retornar a soma de 'a' e 'b'

	// fmt.Println(b) // Isso causaria um erro porque 'b' não está definido nesse escopo
	// Um escopo pai não pode acessar variáveis de um escopo filho
	return func(b int) int {
		// Porém um escopo filho pode acessar variáveis de um escopo pai
		return a + b
	}
}

// Isso é uma função variádica em Go
// Função variádica é uma função que pode receber um número variável de argumentos
// Nesse caso, a função somarMais pode receber qualquer número de inteiros
// func(a string, b byte, nums ...int, c string) Isso não é válido, pois os parâmetros variádicos devem ser os últimos sempre
func somarMais(nums ...int) int {
	var out int
	for _, n := range nums {
		out += n
	}
	return out
}

func somarMaisRange() int {
	var out int
	for range 10 {
		out++
	}
	return out
}
