package importer

import (
	"log"
	"sync"
)

type progressStore interface {
	SetTotal(id string, total int)
	AddResultado(id string, valida bool, linhaValida *LinhaValida, erro *LinhaErro)
	Complete(id string)
	Fail(id, mensagem string)
	GetImport(id string) (Importacao, bool)
}

type Processor struct {
	store     progressStore
	reader    *CSVReader
	validator *Validator
	workers   int
}

func NewProcessor(store progressStore, workers int) *Processor {
	if workers <= 0 {
		workers = 20
	}

	return &Processor{
		store:     store,
		reader:    NewCSVReader(),
		validator: NewValidator(),
		workers:   workers,
	}
}

func (p *Processor) Process(importID string, arquivo []byte) {
	total, err := p.reader.CountRows(arquivo)
	if err != nil {
		p.failImport(importID, err)
		return
	}

	p.store.SetTotal(importID, total)
	p.logStart(importID, total)
	if total == 0 {
		p.store.Complete(importID)
		p.logCompletion(importID)
		return
	}

	jobsCh, readerErrCh := p.reader.StreamJobs(arquivo)
	resultsCh := make(chan ValidationResult, p.workers)

	var wg sync.WaitGroup
	for i := 0; i < p.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobsCh {
				resultsCh <- p.validator.Validate(job)
			}
		}()
	}

	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	p.agregarResultadosOrdenados(importID, resultsCh, firstCSVDataLine)
	if err := <-readerErrCh; err != nil {
		p.failImport(importID, err)
		return
	}

	p.store.Complete(importID)
	p.logCompletion(importID)
}

func (p *Processor) agregarResultadosOrdenados(importID string, resultsCh <-chan ValidationResult, primeiraLinha int) {
	pending := make(map[int]ValidationResult)
	duplicados := make(map[string]struct{})
	proximaLinha := primeiraLinha

	for resultado := range resultsCh {
		pending[resultado.Linha] = resultado

		for {
			atual, ok := pending[proximaLinha]
			if !ok {
				break
			}

			delete(pending, proximaLinha)
			p.processarResultado(importID, atual, duplicados)
			proximaLinha++
		}
	}
}

func (p *Processor) processarResultado(importID string, resultado ValidationResult, duplicados map[string]struct{}) {
	if resultado.Valida {
		if _, existe := duplicados[resultado.DuplicateKey]; existe {
			erro := LinhaErro{
				Linha:  resultado.Linha,
				Dados:  resultado.Dados,
				Motivo: DuplicateLineError,
			}
			p.store.AddResultado(importID, false, nil, &erro)
			return
		}

		duplicados[resultado.DuplicateKey] = struct{}{}
		linhaValida := LinhaValida{
			Linha: resultado.Linha,
			Dados: resultado.Dados,
		}
		p.store.AddResultado(importID, true, &linhaValida, nil)
		return
	}

	erro := LinhaErro{
		Linha:  resultado.Linha,
		Dados:  resultado.Dados,
		Motivo: resultado.Motivo,
	}
	p.store.AddResultado(importID, false, nil, &erro)
}

func (p *Processor) failImport(importID string, err error) {
	p.store.Fail(importID, err.Error())
	p.logFailure(importID, err)
}

func (p *Processor) logStart(importID string, total int) {
	log.Printf("importacao id=%s iniciada total=%d workers=%d", importID, total, p.workers)
}

func (p *Processor) logCompletion(importID string) {
	importacao, ok := p.store.GetImport(importID)
	if !ok {
		log.Printf("importacao id=%s concluida", importID)
		return
	}

	duracao := importacao.FimEm.Sub(importacao.InicioEm)
	log.Printf(
		"importacao id=%s concluida arquivo=%q duracao=%s total=%d processadas=%d validas=%d invalidas=%d",
		importacao.ID,
		importacao.Arquivo,
		duracao,
		importacao.Total,
		importacao.Processadas,
		importacao.Validas,
		importacao.Invalidas,
	)
}

func (p *Processor) logFailure(importID string, err error) {
	importacao, ok := p.store.GetImport(importID)
	if !ok {
		log.Printf("importacao id=%s falhou erro=%q", importID, err.Error())
		return
	}

	duracao := importacao.FimEm.Sub(importacao.InicioEm)
	log.Printf(
		"importacao id=%s falhou arquivo=%q duracao=%s total=%d processadas=%d validas=%d invalidas=%d erro=%q",
		importacao.ID,
		importacao.Arquivo,
		duracao,
		importacao.Total,
		importacao.Processadas,
		importacao.Validas,
		importacao.Invalidas,
		err.Error(),
	)
}
