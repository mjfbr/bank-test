package generator

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

var (
	firstNames = []string{
		"Michell", "Pedro", "Evelyn",
	}
	lastNames = []string{
		"Ferreira", "Silva", "Sobreme 01",
	}
)

type Person struct {
	Name  string
	TaxID string // CPF formatado, ex.: "123.456.789-09"
}

// Random cria uma pessoa aleatória com CPF válido.
// Recebe *rand.Rand para permitir seed determinística nos testes.
func Random(r *rand.Rand) Person {
	if r == nil {
		r = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	return Person{
		Name:  firstNames[r.Intn(len(firstNames))] + " " + lastNames[r.Intn(len(lastNames))],
		TaxID: RandomCPF(r),
	}
}

// RandomCPF gera um CPF válido (11 dígitos com verificadores corretos).
func RandomCPF(r *rand.Rand) string {
	digits := make([]int, 11)
	for i := 0; i < 9; i++ {
		digits[i] = r.Intn(10)
	}
	digits[9] = verifier(digits[:9], 10)
	digits[10] = verifier(digits[:10], 11)

	s := ""
	for _, d := range digits {
		s += strconv.Itoa(d)
	}
	return fmt.Sprintf("%s.%s.%s-%s", s[:3], s[3:6], s[6:9], s[9:11])
}

// verifier calcula um dígito verificador de CPF.
// digits é o slice base; factor é o peso inicial (10 ou 11).
func verifier(digits []int, factor int) int {
	sum := 0
	for _, d := range digits {
		sum += d * factor
		factor--
	}
	r := (sum * 10) % 11
	if r == 10 {
		return 0
	}
	return r
}

// RandomAmount devolve um valor entre R$ 5,00 e R$ 5.000,00 (em centavos).
func RandomAmount(r *rand.Rand) int64 {
	if r == nil {
		r = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	return int64(500 + r.Intn(500_000-500+1))
}
