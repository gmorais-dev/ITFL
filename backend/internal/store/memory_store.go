package store

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"desafio-jr1/backend/internal/importer"
)

type MemoryStore struct {
	mu      sync.RWMutex
	counter uint64
	items   map[string]*registroImportacao
}

type registroImportacao struct {
	mu     sync.RWMutex
	Resumo importer.Importacao
	Erros  []importer.LinhaErro
	Validas []importer.LinhaValida
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		items: make(map[string]*registroImportacao),
	}
}

func (s *MemoryStore) CreateImport(nomeArquivo string) importer.Importacao {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.counter++
	id := fmt.Sprintf("imp-%d-%d", time.Now().UTC().UnixNano(), s.counter)
	inicio := time.Now().UTC()

	resumo := importer.Importacao{
		ID:         id,
		Arquivo:    nomeArquivo,
		Status:     importer.StatusProcessando,
		InicioEm:   inicio,
		Percentual: 0,
	}

	s.items[id] = &registroImportacao{
		Resumo: resumo,
		Erros:  make([]importer.LinhaErro, 0),
		Validas: make([]importer.LinhaValida, 0),
	}

	return resumo
}

func (s *MemoryStore) SetTotal(id string, total int) {
	registro, ok := s.getRegistro(id)
	if !ok {
		return
	}

	registro.mu.Lock()
	defer registro.mu.Unlock()

	registro.Resumo.Total = total
	atualizarPercentual(&registro.Resumo)
}

func (s *MemoryStore) AddResultado(id string, valida bool, linhaValida *importer.LinhaValida, erro *importer.LinhaErro) {
	registro, ok := s.getRegistro(id)
	if !ok {
		return
	}

	registro.mu.Lock()
	defer registro.mu.Unlock()

	registro.Resumo.Processadas++
	if valida {
		registro.Resumo.Validas++
		if linhaValida != nil {
			registro.Validas = append(registro.Validas, clonarLinhaValida(*linhaValida))
		}
	} else {
		registro.Resumo.Invalidas++
		if erro != nil {
			registro.Erros = append(registro.Erros, clonarErro(*erro))
		}
	}

	atualizarPercentual(&registro.Resumo)
}

func (s *MemoryStore) Complete(id string) {
	registro, ok := s.getRegistro(id)
	if !ok {
		return
	}

	registro.mu.Lock()
	defer registro.mu.Unlock()

	fim := time.Now().UTC()
	registro.Resumo.Status = importer.StatusConcluido
	registro.Resumo.FimEm = &fim
	atualizarPercentual(&registro.Resumo)
}

func (s *MemoryStore) Fail(id, mensagem string) {
	registro, ok := s.getRegistro(id)
	if !ok {
		return
	}

	registro.mu.Lock()
	defer registro.mu.Unlock()

	fim := time.Now().UTC()
	registro.Resumo.Status = importer.StatusErro
	registro.Resumo.Mensagem = mensagem
	registro.Resumo.FimEm = &fim
	atualizarPercentual(&registro.Resumo)
}

func (s *MemoryStore) List() []importer.Importacao {
	s.mu.RLock()
	registros := make([]*registroImportacao, 0, len(s.items))
	for _, registro := range s.items {
		registros = append(registros, registro)
	}
	s.mu.RUnlock()

	importacoes := make([]importer.Importacao, 0, len(registros))
	for _, registro := range registros {
		importacoes = append(importacoes, registro.snapshot())
	}

	sort.Slice(importacoes, func(i, j int) bool {
		return importacoes[i].InicioEm.After(importacoes[j].InicioEm)
	})

	return importacoes
}

func (s *MemoryStore) GetImport(id string) (importer.Importacao, bool) {
	registro, ok := s.getRegistro(id)
	if !ok {
		return importer.Importacao{}, false
	}

	return registro.snapshot(), true
}

func (s *MemoryStore) GetErrors(id string, page, limit int) (importer.ErrosImportacao, bool) {
	registro, ok := s.getRegistro(id)
	if !ok {
		return importer.ErrosImportacao{}, false
	}

	registro.mu.RLock()
	defer registro.mu.RUnlock()

	total := len(registro.Erros)
	page, limit = normalizarPaginacao(page, limit, total)
	inicio, fim := calcularIntervaloPaginacao(page, limit, total)

	erros := make([]importer.LinhaErro, 0, fim-inicio)
	for _, erro := range registro.Erros[inicio:fim] {
		erros = append(erros, clonarErro(erro))
	}

	return importer.ErrosImportacao{
		ID:      registro.Resumo.ID,
		Arquivo: registro.Resumo.Arquivo,
		Total:   total,
		Page:    page,
		Limit:   limit,
		Erros:   erros,
	}, true
}

func (s *MemoryStore) GetValidRows(id string) (importer.ValidasImportacao, bool) {
	registro, ok := s.getRegistro(id)
	if !ok {
		return importer.ValidasImportacao{}, false
	}

	registro.mu.RLock()
	defer registro.mu.RUnlock()

	linhas := make([]importer.LinhaValida, 0, len(registro.Validas))
	for _, linha := range registro.Validas {
		linhas = append(linhas, clonarLinhaValida(linha))
	}

	return importer.ValidasImportacao{
		ID:      registro.Resumo.ID,
		Arquivo: registro.Resumo.Arquivo,
		Validas: len(registro.Validas),
		Linhas:  linhas,
	}, true
}

func (s *MemoryStore) getRegistro(id string) (*registroImportacao, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	registro, ok := s.items[id]
	return registro, ok
}

func atualizarPercentual(importacao *importer.Importacao) {
	if importacao.Total == 0 {
		if importacao.Status == importer.StatusConcluido {
			importacao.Percentual = 100
			return
		}
		importacao.Percentual = 0
		return
	}

	importacao.Percentual = (float64(importacao.Processadas) / float64(importacao.Total)) * 100
	if importacao.Percentual > 100 {
		importacao.Percentual = 100
	}
}

func copiarResumo(resumo importer.Importacao) importer.Importacao {
	copia := resumo
	if resumo.FimEm != nil {
		fim := *resumo.FimEm
		copia.FimEm = &fim
	}
	return copia
}

func clonarErro(erro importer.LinhaErro) importer.LinhaErro {
	dados := make(map[string]string, len(erro.Dados))
	for chave, valor := range erro.Dados {
		dados[chave] = valor
	}

	return importer.LinhaErro{
		Linha:  erro.Linha,
		Dados:  dados,
		Motivo: erro.Motivo,
	}
}

func clonarLinhaValida(linha importer.LinhaValida) importer.LinhaValida {
	dados := make(map[string]string, len(linha.Dados))
	for chave, valor := range linha.Dados {
		dados[chave] = valor
	}

	return importer.LinhaValida{
		Linha: linha.Linha,
		Dados: dados,
	}
}

func (r *registroImportacao) snapshot() importer.Importacao {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return copiarResumo(r.Resumo)
}

func normalizarPaginacao(page, limit, total int) (int, int) {
	if page <= 0 {
		page = 1
	}

	if limit <= 0 {
		if total == 0 {
			return page, 0
		}
		return page, total
	}

	return page, limit
}

func calcularIntervaloPaginacao(page, limit, total int) (int, int) {
	if total == 0 || limit == 0 {
		return 0, 0
	}

	inicio := (page - 1) * limit
	if inicio >= total {
		return total, total
	}

	fim := inicio + limit
	if fim > total {
		fim = total
	}

	return inicio, fim
}
