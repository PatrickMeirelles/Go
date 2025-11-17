package pacote

import (
	"fmt"
	"myFirstGoProject/pacote/internal/foo"
)

var Bar string = "Bar from pacote"

func PrintMinha() {
	fmt.Println(foo.Minha)
}
