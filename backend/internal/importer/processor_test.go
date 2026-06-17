package importer

import (
	"bytes"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestValidatorAplicaRegrasNumericas(t *testing.T) {
	t.Parallel()

	validator := NewValidator()

	resultado := validator.Validate(Job{
		Linha: 2,
		Dados: map[string]string{
			"origem":   "SAO PAULO",
			"destino":  "RIO DE JANEIRO",
			"peso_min": "10",
			"peso_max": "5",
			"valor":    "45.90",
		},
	})

	if resultado.Valida {
		t.Fatalf("esperava linha invalida, mas foi valida")
	}

	if resultado.Motivo != "peso_max deve ser maior que peso_min" {
		t.Fatalf("motivo inesperado: %s", resultado.Motivo)
	}
}

func TestProcessorMantemPrimeiraDuplicidadeComoValida(t *testing.T) {
	t.Parallel()

	store := newTestStore()
	processor := NewProcessor(store, 4)
	csvData := []byte("origem,destino,peso_min,peso_max,valor\nSAO PAULO,RIO,0,10,10\nSAO PAULO,RIO,0,10,20\n")

	processor.Process("imp-teste", csvData)

	resumo := store.snapshot()
	if resumo.Processadas != 2 {
		t.Fatalf("esperava 2 linhas processadas, recebi %d", resumo.Processadas)
	}
	if resumo.Validas != 1 {
		t.Fatalf("esperava 1 linha valida, recebi %d", resumo.Validas)
	}
	if resumo.Invalidas != 1 {
		t.Fatalf("esperava 1 linha invalida, recebi %d", resumo.Invalidas)
	}
	if len(store.errors()) != 1 {
		t.Fatalf("esperava 1 erro, recebi %d", len(store.errors()))
	}
	if len(store.validRows()) != 1 {
		t.Fatalf("esperava 1 linha valida exportavel, recebi %d", len(store.validRows()))
	}
}

func TestProcessorLinhaInvalidaNaoReservaChaveDeDuplicidade(t *testing.T) {
	t.Parallel()

	store := newTestStore()
	processor := NewProcessor(store, 4)
	csvData := []byte("origem,destino,peso_min,peso_max,valor\nSAO PAULO,RIO,-1,10,10\nSAO PAULO,RIO,0,10,20\n")

	processor.Process("imp-contrato-duplicidade", csvData)

	resumo := store.snapshot()
	if resumo.Validas != 1 {
		t.Fatalf("esperava 1 linha valida, recebi %d", resumo.Validas)
	}
	if resumo.Invalidas != 1 {
		t.Fatalf("esperava 1 linha invalida, recebi %d", resumo.Invalidas)
	}

	erros := store.errors()
	if len(erros) != 1 {
		t.Fatalf("esperava 1 erro, recebi %d", len(erros))
	}
	if erros[0].Motivo != "peso_min nao pode ser negativo" {
		t.Fatalf("motivo inesperado: %s", erros[0].Motivo)
	}
}

func TestProcessorNormalizaEspacosECaixaNaDuplicidade(t *testing.T) {
	t.Parallel()

	store := newTestStore()
	processor := NewProcessor(store, 4)
	csvData := []byte("origem,destino,peso_min,peso_max,valor\n Sao Paulo ,rio,0,10,10\nSAO PAULO,RIO,0,10,20\n")

	processor.Process("imp-normalizacao-duplicidade", csvData)

	erros := store.errors()
	if len(erros) != 1 {
		t.Fatalf("esperava 1 erro, recebi %d", len(erros))
	}
	if erros[0].Motivo != DuplicateLineError {
		t.Fatalf("motivo inesperado: %s", erros[0].Motivo)
	}
}

func TestProcessorProcessa5000LinhasAteDezSegundos(t *testing.T) {
	store := newTestStore()
	processor := NewProcessor(store, 20)

	csvData := montarCSVValido(5000)
	inicio := time.Now()

	processor.Process("imp-performance", csvData)

	duracao := time.Since(inicio)
	if duracao > 10*time.Second {
		t.Fatalf("processamento levou %s e excedeu o limite de 10s", duracao)
	}

	resumo := store.snapshot()
	if resumo.Processadas != 5000 {
		t.Fatalf("esperava 5000 linhas processadas, recebi %d", resumo.Processadas)
	}
	if resumo.Invalidas != 0 {
		t.Fatalf("esperava 0 linhas invalidas, recebi %d", resumo.Invalidas)
	}
	if resumo.Status != StatusConcluido {
		t.Fatalf("esperava status concluido, recebi %s", resumo.Status)
	}
}

type testStore struct {
	mu     sync.Mutex
	resumo Importacao
	erros  []LinhaErro
	validas []LinhaValida
}

func newTestStore() *testStore {
	return &testStore{
		resumo: Importacao{
			Status:   StatusProcessando,
			InicioEm: time.Now().UTC(),
		},
		erros:   make([]LinhaErro, 0),
		validas: make([]LinhaValida, 0),
	}
}

func (s *testStore) SetTotal(_ string, total int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resumo.Total = total
}

func (s *testStore) AddResultado(_ string, valida bool, linhaValida *LinhaValida, erro *LinhaErro) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.resumo.Processadas++
	if valida {
		s.resumo.Validas++
		if linhaValida != nil {
			s.validas = append(s.validas, *linhaValida)
		}
		return
	}

	s.resumo.Invalidas++
	if erro != nil {
		s.erros = append(s.erros, *erro)
	}
}

func (s *testStore) Complete(_ string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resumo.Status = StatusConcluido
	fim := time.Now().UTC()
	s.resumo.FimEm = &fim
}

func (s *testStore) Fail(_ string, mensagem string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resumo.Status = StatusErro
	s.resumo.Mensagem = mensagem
	fim := time.Now().UTC()
	s.resumo.FimEm = &fim
}

func (s *testStore) GetImport(_ string) (Importacao, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.resumo, true
}

func (s *testStore) snapshot() Importacao {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.resumo
}

func (s *testStore) errors() []LinhaErro {
	s.mu.Lock()
	defer s.mu.Unlock()
	copia := make([]LinhaErro, len(s.erros))
	copy(copia, s.erros)
	return copia
}

func (s *testStore) validRows() []LinhaValida {
	s.mu.Lock()
	defer s.mu.Unlock()
	copia := make([]LinhaValida, len(s.validas))
	copy(copia, s.validas)
	return copia
}

func montarCSVValido(total int) []byte {
	var buffer bytes.Buffer
	buffer.WriteString("origem,destino,peso_min,peso_max,valor\n")
	for i := 0; i < total; i++ {
		fmt.Fprintf(&buffer, "ORIGEM %d,DESTINO %d,%d,%d,%.2f\n", i, i, i, i+1, float64(i+1))
	}
	return buffer.Bytes()
}
