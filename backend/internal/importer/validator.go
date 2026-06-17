package importer

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Validator struct{}

func NewValidator() *Validator {
	return &Validator{}
}

func (v *Validator) Validate(job Job) ValidationResult {
	time.Sleep(10 * time.Millisecond)

	for _, campo := range []string{"origem", "destino", "peso_min", "peso_max", "valor"} {
		if strings.TrimSpace(job.Dados[campo]) == "" {
			return ValidationResult{
				Linha:  job.Linha,
				Dados:  job.Dados,
				Valida: false,
				Motivo: fmt.Sprintf("campo %s e obrigatorio", campo),
			}
		}
	}

	pesoMin, err := parseNumero(job.Dados["peso_min"])
	if err != nil {
		return ValidationResult{
			Linha:  job.Linha,
			Dados:  job.Dados,
			Valida: false,
			Motivo: "peso_min deve ser um numero valido",
		}
	}

	pesoMax, err := parseNumero(job.Dados["peso_max"])
	if err != nil {
		return ValidationResult{
			Linha:  job.Linha,
			Dados:  job.Dados,
			Valida: false,
			Motivo: "peso_max deve ser um numero valido",
		}
	}

	valor, err := parseNumero(job.Dados["valor"])
	if err != nil {
		return ValidationResult{
			Linha:  job.Linha,
			Dados:  job.Dados,
			Valida: false,
			Motivo: "valor deve ser um numero valido",
		}
	}

	if pesoMin < 0 {
		return ValidationResult{
			Linha:  job.Linha,
			Dados:  job.Dados,
			Valida: false,
			Motivo: "peso_min nao pode ser negativo",
		}
	}

	if pesoMax <= pesoMin {
		return ValidationResult{
			Linha:  job.Linha,
			Dados:  job.Dados,
			Valida: false,
			Motivo: "peso_max deve ser maior que peso_min",
		}
	}

	if valor <= 0 {
		return ValidationResult{
			Linha:  job.Linha,
			Dados:  job.Dados,
			Valida: false,
			Motivo: "valor deve ser maior que zero",
		}
	}

	return ValidationResult{
		Linha:        job.Linha,
		Dados:        job.Dados,
		Valida:       true,
		DuplicateKey: gerarChaveDuplicidade(job.Dados["origem"], job.Dados["destino"], pesoMin, pesoMax),
	}
}

func parseNumero(valor string) (float64, error) {
	normalizado := strings.TrimSpace(valor)
	return strconv.ParseFloat(normalizado, 64)
}

func gerarChaveDuplicidade(origem, destino string, pesoMin, pesoMax float64) string {
	return fmt.Sprintf(
		"%s|%s|%.6f|%.6f",
		normalizarTexto(origem),
		normalizarTexto(destino),
		pesoMin,
		pesoMax,
	)
}

func normalizarTexto(valor string) string {
	return strings.ToUpper(strings.TrimSpace(valor))
}
