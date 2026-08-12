package main

import (
	"regexp"
	"strings"
	"fmt"
	"os"
	"encoding/csv"
	"path/filepath"

	"github.com/xuri/excelize/v2"
	"github.com/gen2brain/beeep"
	"golang.org/x/text/unicode/norm"
)

var (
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
		case len(cpf(s)) == 11:
			return CPF
		case regPrice.MatchString(s):
			return Price
		case regName.MatchString(s):
			return Name
		default:
			return -1
	}
}

func get(row []string, i int) string {
	if i < len(row) {
		return row[i]
	}

	return ""
}

func detectColumns(data [][]string) ([3]int, error) {
	var cols = [3]int{-1, -1, -1}

	if len(data) < 2 {
		return cols, fmt.Errorf("Arquivo sem dados suficientes.")
	}

	for columns := range 3 {
		expected := -1

		for rowIdx, row := range data[1:] {
			cell := strings.TrimSpace(get(row, columns))

			if cell == "" {
				continue
			}

			cellType := getType(cell)
			if cellType == -1 {
				return cols, fmt.Errorf("Coluna %d, linha %d: valor inválido %q.", columns + 1, rowIdx + 2, cell)
			}

			if expected == -1 {
				expected = cellType
			} else if expected != cellType {
				return cols, fmt.Errorf("Coluna %d, linha %d: tipo inconsistente.", columns + 1, rowIdx + 2)
			}
		}

		if expected == -1 {
			return cols, fmt.Errorf("Coluna %d está vazia.", columns + 1)
		}

		cols[expected] = columns
	}

	for idx, name := range []string{"CPF", "Nome", "Valor"} {
		if cols[idx] == -1 {
			return cols, fmt.Errorf("Nenhuma coluna de %s encontrada.", name)
		}
	}

	return cols, nil
}

func cpf(value string) string {
	return regNonDigit.ReplaceAllString(strings.TrimSpace(value), "")
}

func name(value string) string {
	var b strings.Builder

	t := norm.NFD.String(value)

	b.Grow(len(t))

	for _, r := range t {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == ' ' {
			b.WriteRune(r)
		}
	}

	pieces := strings.Fields(b.String())

	return strings.ToUpper(strings.Join(pieces, " "))
}

func price(value string) string {
	value = regPricePrefix.ReplaceAllString(strings.TrimSpace(value), "")

	if strings.Contains(value, ",") {
		value = strings.ReplaceAll(value, ".", "")
		value = strings.ReplaceAll(value, ",", ".")
	}

	return value
}

func loadExcel(path string) ([][]string, error) {
	file, err := excelize.OpenFile(path)
	if err != nil {
		return nil, err
	}

	defer file.Close()

	sheetList := file.GetSheetList()
	if len(sheetList) == 0 {
		return nil, fmt.Errorf("O arquivo não tem planilhas!")
	}

	return file.GetRows(sheetList[0])
}

func saveCSV(path string, rows [][]string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	defer file.Close()

	file.Write([]byte {0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(file)
	writer.Comma = ';'

	defer writer.Flush()

	writer.Write([]string{"CPF", "Nome", "Valor"})

	for _, r := range rows {
		writer.Write(r)
	}

	return writer.Error()
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Especifique um arquivo XLSX para converter.")
		os.Exit(1)
	}

	input := os.Args[1]

	data, err := loadExcel(input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		notifyError(err)
		os.Exit(1)
	}

	cols, err := detectColumns(data)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		notifyError(err)
		os.Exit(1)
	}

	var out [][]string

	for _, row := range data[1:] {
		r := []string {
			cpf(get(row, cols[CPF])),
			name(get(row, cols[Name])),
			price(get(row, cols[Price])),
		}

		if r[0] == "" && r[1] == "" && r[2] == "" {
			continue
		}

		out = append(out, r)
	}

	binary, _ := os.Executable()
	output := filepath.Join(filepath.Dir(binary), strings.TrimSuffix(filepath.Base(input), filepath.Ext(input)) + " FORMATADO.csv")

	if err := saveCSV(output, out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		notifyError(err)
		os.Exit(1)
	}

	beeep.Notify("Receitar", fmt.Sprintf("%d linhas exportadas para\n%s", len(out), output), "")
}

func notify(str string) {
	_ = beeep.Alert("Receitar", str, "")
}

func notifyError(err error) {
	_ = beeep.Alert("Receitar (Erro)", err.Error(), "")
}