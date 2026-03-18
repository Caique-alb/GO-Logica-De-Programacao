
package main

import "fmt"

func main(){
	somaDosValores := soma(42, 13)
	fmt.Println(somaDosValores)

	nome, sobrenome :=(PrintNomeCompleto("caique","albuquerque"))
	nome1, nome2, nome3 := PrintNome("caique")
	fmt.Println(nome1)
	fmt.Println(nome2)
	fmt.Println(nome3)

}

func PrintNome(nome string,)  (string, string, string){
	return nome, nome, nome
}
func PrintNomeCompleto(nome, sobrenome string)  (string, string){
	return nome, sobrenome
}


func subtracao(x int, y int)int{
	return x - y
}

func soma(x int, y int) int{

	return x + y
}

// Func com Letra Maiuscula é Publica, ou seja, pode ser acessada por outros pacotes
//  Func com Letra Minuscula é Privada, ou seja, só pode ser acessada dentro do mesmo pacote
// como utilizar ela fora do pacote : main.printNome