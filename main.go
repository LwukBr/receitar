package main

import (
	"regexp"
)

var (
	regCPF = regexp.MustCompile(`^\d{3}\.?\d{3}\.?\d{3}-?\d{2}$`) // Regex para validar CPF
	regPrice = regexp.MustCompile(`(?i)^(R\$\s*)?\d+([.,]\d+)*$`) // Regex para validar preço
	regName = regexp.MustCompile(`^[\p{L}\s'\-]+$`) // Regex para validar nome
	regNonDigit = regexp.MustCompile(`[^\d]`) // Regex para remover dígitos
	regPricePrefix = regexp.MustCompile(`(?i)^R\$\s*`) // Regex para remover prefixo de preço
)

const (
	CPF = iota
	Name
	Price
)

func getType(s string) int {
	switch {
		case regCPF.MatchString(s):
			return CPF
		case regPrice.MatchString(s):
			return Price
		case regName.MatchString(s):
			return Name
		default:
			return -1
	}
}