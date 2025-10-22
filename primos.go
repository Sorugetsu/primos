package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ehPrimo(numero int) bool {
	if numero < 2 {
		return false
	}
	if numero == 2 {
		return true
	}
	if numero%2 == 0 {
		return false
	}
	for i := 3; i*i <= numero; i += 2 {
		if numero%i == 0 {
			return false
		}
	}
	return true
}

func main() {
	fmt.Print("------------------------------- \n")
	fmt.Print("Verificação de Número Primo \n")
	fmt.Print("------------------------------- \n")
	fmt.Print("Digite um número: ")
	leitor := bufio.NewReader(os.Stdin)
	numeroTexto, _ := leitor.ReadString('\n')
	numeroTexto = strings.TrimSpace(numeroTexto)
	numero64, _ := strconv.ParseInt(numeroTexto, 10, 64)
	numero := int(numero64)
	n := 2
	var contador = 0

	fmt.Println("\n-------------------------------")
	fmt.Println("NÚMEROS PRIMOS ENCONTRADOS:")
	fmt.Println("-------------------------------")

	for n <= numero {
		if ehPrimo(n) {
			fmt.Printf("✓ %d é primo \n", n)
			contador = contador + 1
		} else {
			fmt.Printf("＞﹏＜ %d não é primo \n", n)
		}
		n++
	}
	fmt.Printf("O número total de primos é %d \n", contador)
}
