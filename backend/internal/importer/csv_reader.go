package importer

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

const firstCSVDataLine = 2

type CSVReader struct{}

func NewCSVReader() *CSVReader {
	return &CSVReader{}
}

func (r *CSVReader) CountRows(arquivo []byte) (int, error) {
	reader := newCSVReader(arquivo)
	if _, err := r.readHeader(reader); err != nil {
		return 0, err
	}

	total := 0
	linhaAtual := firstCSVDataLine
	for {
		_, err := reader.Read()
		if err != nil {
			if err == io.EOF {
				return total, nil
			}
			return 0, fmt.Errorf("falha ao ler linha %d do CSV: %w", linhaAtual, err)
		}

		total++
		linhaAtual++
	}
}

func (r *CSVReader) StreamJobs(arquivo []byte) (<-chan Job, <-chan error) {
	jobsCh := make(chan Job)
	errCh := make(chan error, 1)

	go func() {
		defer close(jobsCh)
		defer close(errCh)

		reader := newCSVReader(arquivo)
		indices, err := r.readHeader(reader)
		if err != nil {
			errCh <- err
			return
		}

		linhaAtual := firstCSVDataLine
		for {
			linha, err := reader.Read()
			if err != nil {
				if err == io.EOF {
					errCh <- nil
					return
				}
				errCh <- fmt.Errorf("falha ao ler linha %d do CSV: %w", linhaAtual, err)
				return
			}

			jobsCh <- Job{
				Linha: linhaAtual,
				Dados: montarDadosLinha(indices, linha),
			}
			linhaAtual++
		}
	}()

	return jobsCh, errCh
}

func newCSVReader(arquivo []byte) *csv.Reader {
	reader := csv.NewReader(bytes.NewReader(arquivo))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	return reader
}

func (r *CSVReader) readHeader(reader *csv.Reader) (map[string]int, error) {
	header, err := reader.Read()
	if err != nil {
		if err == io.EOF {
			return nil, fmt.Errorf("arquivo CSV vazio")
		}
		return nil, fmt.Errorf("falha ao ler cabecalho do CSV: %w", err)
	}

	return mapearCabecalho(header)
}

func montarDadosLinha(indices map[string]int, linha []string) map[string]string {
	dados := make(map[string]string, len(indices))
	for campo, indice := range indices {
		if indice < len(linha) {
			dados[campo] = linha[indice]
			continue
		}
		dados[campo] = ""
	}
	return dados
}

func mapearCabecalho(header []string) (map[string]int, error) {
	indices := make(map[string]int, len(header))
	for indice, campo := range header {
		indices[normalizarCabecalho(campo)] = indice
	}

	obrigatorios := []string{"origem", "destino", "peso_min", "peso_max", "valor"}
	for _, campo := range obrigatorios {
		if _, ok := indices[campo]; !ok {
			return nil, fmt.Errorf("cabecalho invalido: campo obrigatorio %s ausente", campo)
		}
	}

	return indices, nil
}

func normalizarCabecalho(valor string) string {
	return strings.ToLower(strings.TrimSpace(valor))
}
