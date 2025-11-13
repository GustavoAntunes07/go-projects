package main

import (
    "fmt"
    "calc"
)
	
func main() {
	// declarações de variáveis
	var num int = 2;
	var nome string = "Gustavo"
	idade := 18
	cidade := "Itu"
	// printando no console
	fmt.Println("Hello world!")
	fmt.Println("Number:", num)
	fmt.Println("Nome:", nome)
	fmt.Println("Idade:", idade)
	fmt.Println("Cidade:", cidade)
	// usando a struct Pessoa do pacote example
	fmt.Println("Pessoa:", p)
	// usando a função Soma do pacote calc
	resultado := calc.Soma(5, 7)
	fmt.Println("Resultado da soma:", resultado)
}