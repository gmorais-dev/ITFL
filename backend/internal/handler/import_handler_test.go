package handler

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"desafio-jr1/backend/internal/importer"
	"desafio-jr1/backend/internal/store"
)

func TestImportarAceitaMultipartEProcessaEmBackground(t *testing.T) {
	t.Parallel()

	store, httpHandler := newTestHTTPHandler(4)
	req := newMultipartRequest(
		t,
		"/api/importar",
		"files",
		"fretes.csv",
		"origem,destino,peso_min,peso_max,valor\nSAO PAULO,RIO,0,10,10\n",
	)

	recorder := httptest.NewRecorder()
	httpHandler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusAccepted {
		t.Fatalf("esperava status 202, recebi %d", recorder.Code)
	}

	var response struct {
		Importacoes []importer.Importacao `json:"importacoes"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("falha ao ler resposta: %v", err)
	}
	if len(response.Importacoes) != 1 {
		t.Fatalf("esperava 1 importacao, recebi %d", len(response.Importacoes))
	}

	importacao := waitForImportacaoConcluida(t, store, response.Importacoes[0].ID, 2*time.Second)
	if importacao.Status != importer.StatusConcluido {
		t.Fatalf("esperava status concluido, recebi %s", importacao.Status)
	}
	if importacao.Total != 1 || importacao.Processadas != 1 || importacao.Validas != 1 {
		t.Fatalf("resumo inesperado: %+v", importacao)
	}
}

func TestImportarReprovaQuandoCampoFilesNaoEhEnviado(t *testing.T) {
	t.Parallel()

	_, httpHandler := newTestHTTPHandler(2)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("campo_incorreto", "sem arquivo"); err != nil {
		t.Fatalf("falha ao montar multipart: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("falha ao finalizar multipart: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/importar", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	recorder := httptest.NewRecorder()
	httpHandler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("esperava status 400, recebi %d", recorder.Code)
	}
}

func TestBuscarErrosAplicaPaginacaoNoBackend(t *testing.T) {
	t.Parallel()

	store, httpHandler := newTestHTTPHandler(2)
	importacao := store.CreateImport("fretes.csv")
	store.SetTotal(importacao.ID, 3)
	store.AddResultado(importacao.ID, false, nil, &importer.LinhaErro{
		Linha:  2,
		Dados:  map[string]string{"origem": ""},
		Motivo: "campo origem e obrigatorio",
	})
	store.AddResultado(importacao.ID, false, nil, &importer.LinhaErro{
		Linha:  3,
		Dados:  map[string]string{"peso_min": "-1"},
		Motivo: "peso_min nao pode ser negativo",
	})
	store.Complete(importacao.ID)

	req := httptest.NewRequest(http.MethodGet, "/api/importacoes/"+importacao.ID+"/erros?page=2&limit=1", nil)
	recorder := httptest.NewRecorder()
	httpHandler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("esperava status 200, recebi %d", recorder.Code)
	}

	var response importer.ErrosImportacao
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("falha ao ler resposta: %v", err)
	}
	if response.Total != 2 || response.Page != 2 || response.Limit != 1 {
		t.Fatalf("metadados inesperados: %+v", response)
	}
	if len(response.Erros) != 1 || response.Erros[0].Linha != 3 {
		t.Fatalf("pagina inesperada: %+v", response.Erros)
	}
}

func TestExportarValidasRetornaJSONParaDownload(t *testing.T) {
	t.Parallel()

	store, httpHandler := newTestHTTPHandler(2)
	importacao := store.CreateImport("fretes.csv")
	store.SetTotal(importacao.ID, 2)
	store.AddResultado(importacao.ID, true, &importer.LinhaValida{
		Linha: 2,
		Dados: map[string]string{
			"origem":   "SAO PAULO",
			"destino":  "RIO",
			"peso_min": "0",
			"peso_max": "10",
			"valor":    "10",
		},
	}, nil)
	store.Complete(importacao.ID)

	req := httptest.NewRequest(http.MethodGet, "/api/importacoes/"+importacao.ID+"/validas", nil)
	recorder := httptest.NewRecorder()
	httpHandler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("esperava status 200, recebi %d", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content-type inesperado: %s", got)
	}
	if got := recorder.Header().Get("Content-Disposition"); got != `attachment; filename="fretes-validas.json"` {
		t.Fatalf("content-disposition inesperado: %s", got)
	}

	var response importer.ValidasImportacao
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("falha ao ler resposta: %v", err)
	}
	if response.Validas != 1 || len(response.Linhas) != 1 {
		t.Fatalf("payload inesperado: %+v", response)
	}
	if response.Linhas[0].Linha != 2 {
		t.Fatalf("linha valida inesperada: %+v", response.Linhas[0])
	}
}

func TestFluxoFimAFimDaImportacao(t *testing.T) {
	t.Parallel()

	_, httpHandler := newTestHTTPHandler(4)
	req := newMultipartRequest(
		t,
		"/api/importar",
		"files",
		"fretes.csv",
		"origem,destino,peso_min,peso_max,valor\nSAO PAULO,RIO,0,10,10\n,RIO,0,5,11\nSAO PAULO,RIO,0,10,12\n",
	)

	recorder := httptest.NewRecorder()
	httpHandler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusAccepted {
		t.Fatalf("esperava status 202, recebi %d", recorder.Code)
	}

	var uploadResponse struct {
		Importacoes []importer.Importacao `json:"importacoes"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &uploadResponse); err != nil {
		t.Fatalf("falha ao ler upload: %v", err)
	}
	if len(uploadResponse.Importacoes) != 1 {
		t.Fatalf("esperava 1 importacao, recebi %d", len(uploadResponse.Importacoes))
	}

	importacaoID := uploadResponse.Importacoes[0].ID
	resumo := waitForResumoViaHTTP(t, httpHandler, importacaoID, 2*time.Second)
	if resumo.Total != 3 || resumo.Processadas != 3 || resumo.Validas != 1 || resumo.Invalidas != 2 {
		t.Fatalf("resumo inesperado: %+v", resumo)
	}

	page1 := buscarErrosViaHTTP(t, httpHandler, importacaoID, 1, 1)
	if page1.Total != 2 || len(page1.Erros) != 1 || page1.Erros[0].Linha != 3 {
		t.Fatalf("primeira pagina inesperada: %+v", page1)
	}

	page2 := buscarErrosViaHTTP(t, httpHandler, importacaoID, 2, 1)
	if page2.Total != 2 || len(page2.Erros) != 1 || page2.Erros[0].Motivo != importer.DuplicateLineError {
		t.Fatalf("segunda pagina inesperada: %+v", page2)
	}
}

func newTestHTTPHandler(workers int) (*store.MemoryStore, http.Handler) {
	memoryStore := store.NewMemoryStore()
	processor := importer.NewProcessor(memoryStore, workers)
	importHandler := NewImportHandler(memoryStore, processor)

	mux := http.NewServeMux()
	importHandler.Register(mux)
	return memoryStore, mux
}

func newMultipartRequest(t *testing.T, path, fieldName, fileName, content string) *http.Request {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(fieldName, fileName)
	if err != nil {
		t.Fatalf("falha ao criar arquivo multipart: %v", err)
	}
	if _, err := part.Write([]byte(content)); err != nil {
		t.Fatalf("falha ao escrever arquivo multipart: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("falha ao finalizar multipart: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func waitForImportacaoConcluida(t *testing.T, memoryStore *store.MemoryStore, id string, timeout time.Duration) importer.Importacao {
	t.Helper()

	limite := time.Now().Add(timeout)
	for time.Now().Before(limite) {
		importacao, ok := memoryStore.GetImport(id)
		if ok && importacao.Status == importer.StatusConcluido {
			return importacao
		}
		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("timeout aguardando importacao %s concluir", id)
	return importer.Importacao{}
}

func waitForResumoViaHTTP(t *testing.T, httpHandler http.Handler, id string, timeout time.Duration) importer.Importacao {
	t.Helper()

	limite := time.Now().Add(timeout)
	for time.Now().Before(limite) {
		req := httptest.NewRequest(http.MethodGet, "/api/importacoes", nil)
		recorder := httptest.NewRecorder()
		httpHandler.ServeHTTP(recorder, req)
		if recorder.Code != http.StatusOK {
			t.Fatalf("esperava status 200 em listagem, recebi %d", recorder.Code)
		}

		var importacoes []importer.Importacao
		if err := json.Unmarshal(recorder.Body.Bytes(), &importacoes); err != nil {
			t.Fatalf("falha ao ler listagem: %v", err)
		}

		for _, item := range importacoes {
			if item.ID == id && item.Status == importer.StatusConcluido {
				return item
			}
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("timeout aguardando resumo HTTP da importacao %s", id)
	return importer.Importacao{}
}

func buscarErrosViaHTTP(t *testing.T, httpHandler http.Handler, id string, page, limit int) importer.ErrosImportacao {
	t.Helper()

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/importacoes/"+id+"/erros?page="+strconv.Itoa(page)+"&limit="+strconv.Itoa(limit),
		nil,
	)
	recorder := httptest.NewRecorder()
	httpHandler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("esperava status 200 ao buscar erros, recebi %d", recorder.Code)
	}

	var response importer.ErrosImportacao
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("falha ao ler erros: %v", err)
	}
	return response
}
