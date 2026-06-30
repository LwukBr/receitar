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

type tipoColuna uint8 // Tipo enumerado para as colunas, representando CPF, Nome e Valor.

const (
	Desconhecido tipoColuna = iota // começa com 0
	CPF
	Name
	Price
)