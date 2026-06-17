package importer

import "time"

type ImportStatus string

const (
	StatusPendente    ImportStatus = "pendente"
	StatusProcessando ImportStatus = "processando"
	StatusConcluido   ImportStatus = "concluido"
	StatusErro        ImportStatus = "erro"
)

const DuplicateRuleContract = "apenas linhas estruturalmente validas participam da duplicidade; a primeira ocorrencia valida da chave normalizada origem+destino+peso_min+peso_max e aceita"

const DuplicateLineError = "linha duplicada com mesma combinacao de origem, destino, peso_min e peso_max"

type Importacao struct {
	ID          string       `json:"id"`
	Arquivo     string       `json:"arquivo"`
	Status      ImportStatus `json:"status"`
	Total       int          `json:"total"`
	Validas     int          `json:"validas"`
	Invalidas   int          `json:"invalidas"`
	Processadas int          `json:"processadas"`
	Percentual  float64      `json:"percentual"`
	InicioEm    time.Time    `json:"inicio_em"`
	FimEm       *time.Time   `json:"fim_em,omitempty"`
	Mensagem    string       `json:"mensagem,omitempty"`
}

type LinhaErro struct {
	Linha  int               `json:"linha"`
	Dados  map[string]string `json:"dados"`
	Motivo string            `json:"motivo"`
}

type LinhaValida struct {
	Linha int               `json:"linha"`
	Dados map[string]string `json:"dados"`
}

type ErrosImportacao struct {
	ID      string      `json:"id"`
	Arquivo string      `json:"arquivo"`
	Total   int         `json:"total"`
	Page    int         `json:"page"`
	Limit   int         `json:"limit"`
	Erros   []LinhaErro `json:"erros"`
}

type ValidasImportacao struct {
	ID      string        `json:"id"`
	Arquivo string        `json:"arquivo"`
	Validas int           `json:"validas"`
	Linhas  []LinhaValida `json:"linhas"`
}

type Job struct {
	Linha int
	Dados map[string]string
}

type ValidationResult struct {
	Linha        int
	Dados        map[string]string
	Valida       bool
	Motivo       string
	DuplicateKey string
}
