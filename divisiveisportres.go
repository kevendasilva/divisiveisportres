package main

import "fmt"

func main() {
	var numeroLimiteInferior int = 0
	var numeroLimiteSuperior int = 100

	var ehDivisivelPorTres bool = false
	var ehDivisivelPorCinco bool = false

	for i := numeroLimiteInferior; i <= numeroLimiteSuperior; i++ {
		ehDivisivelPorTres = i%3 == 0
		ehDivisivelPorCinco = i%5 == 0

		if ehDivisivelPorTres {
			fmt.Print("Pin")
		}

		if ehDivisivelPorCinco {
			fmt.Print("Pan")
		}

		if !ehDivisivelPorTres && !ehDivisivelPorCinco {
			fmt.Print(i)
		}

		fmt.Println()
	}
}
