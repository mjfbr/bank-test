package main

import (
	"fmt"

	"github.com/starkinfra/core-go/starkcore/key"
)

func main() {
	priv, pub := key.Create("keys/")
	fmt.Println("Chaves salvas em ./keys/")
	fmt.Println("Privada (guardar em segredo):\n", priv)
	fmt.Println("Pública (subir na Stark Bank):\n", pub)
}
