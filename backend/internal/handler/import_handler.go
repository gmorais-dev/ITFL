package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"desafio-jr1/backend/internal/importer"
	"desafio-jr1/backend/internal/store"
)

type ImportHandler struct {
	store     *store.MemoryStore
	processor *importer.Processor
}

type arquivoUpload struct {
	nome string
	data []byte
}

func NewImportHandler(store *store.MemoryStore, processor *importer.Processor) *ImportHandler {
	return &ImportHandler{
		store:     store,
		processor: processor,
	}
}

func (h *ImportHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("POST /api/importar", h.Importar)
	mux.HandleFunc("GET /api/importacoes", h.ListarImportacoes)
	mux.HandleFunc("GET /api/importacoes/{id}/erros", h.BuscarErros)
	mux.HandleFunc("GET /api/importacoes/{id}/validas", h.ExportarValidas)
}

func (h *ImportHandler) Health(w http.ResponseWriter, _ *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (h *ImportHandler) Importar(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		respondErro(w, http.StatusBadRequest, fmt.Sprintf("falha ao ler multipart/form-data: %v", err))
		return
	}

	arquivos, err := lerArquivosUpload(r)
	if err != nil {
		respondErro(w, http.StatusBadRequest, err.Error())
		return
	}

	importacoes := make([]importer.Importacao, 0, len(arquivos))
	for _, arquivo := range arquivos {
		importacao := h.store.CreateImport(arquivo.nome)
		importacoes = append(importacoes, importacao)

		dados := arquivo.data
		importID := importacao.ID
		go h.processor.Process(importID, dados)
	}

	respondJSON(w, http.StatusAccepted, map[string]any{
		"importacoes": importacoes,
	})
}

func (h *ImportHandler) ListarImportacoes(w http.ResponseWriter, _ *http.Request) {
	respondJSON(w, http.StatusOK, h.store.List())
}

func (h *ImportHandler) BuscarErros(w http.ResponseWriter, r *http.Request) {
	importacaoID := r.PathValue("id")
	if importacaoID == "" {
		respondErro(w, http.StatusBadRequest, "id da importacao nao informado")
		return
	}

	page, limit, err := parsePaginacaoErros(r)
	if err != nil {
		respondErro(w, http.StatusBadRequest, err.Error())
		return
	}

	erros, ok := h.store.GetErrors(importacaoID, page, limit)
	if !ok {
		respondErro(w, http.StatusNotFound, "importacao nao encontrada")
		return
	}

	respondJSON(w, http.StatusOK, erros)
}

func (h *ImportHandler) ExportarValidas(w http.ResponseWriter, r *http.Request) {
	importacaoID := r.PathValue("id")
	if importacaoID == "" {
		respondErro(w, http.StatusBadRequest, "id da importacao nao informado")
		return
	}

	validas, ok := h.store.GetValidRows(importacaoID)
	if !ok {
		respondErro(w, http.StatusNotFound, "importacao nao encontrada")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, nomeArquivoValidasJSON(validas.Arquivo)))
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(validas)
}

func lerArquivosUpload(r *http.Request) ([]arquivoUpload, error) {
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		return nil, errors.New("nenhum arquivo informado no campo files")
	}

	arquivos := make([]arquivoUpload, 0, len(files))
	for _, header := range files {
		file, err := header.Open()
		if err != nil {
			return nil, fmt.Errorf("falha ao abrir o arquivo %s: %w", header.Filename, err)
		}

		data, readErr := io.ReadAll(file)
		closeErr := file.Close()
		if readErr != nil {
			return nil, fmt.Errorf("falha ao ler o arquivo %s: %w", header.Filename, readErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("falha ao fechar o arquivo %s: %w", header.Filename, closeErr)
		}

		arquivos = append(arquivos, arquivoUpload{
			nome: header.Filename,
			data: data,
		})
	}

	return arquivos, nil
}

func respondErro(w http.ResponseWriter, status int, mensagem string) {
	respondJSON(w, status, map[string]string{
		"erro": mensagem,
	})
}

func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func parsePaginacaoErros(r *http.Request) (int, int, error) {
	query := r.URL.Query()
	pageRaw := strings.TrimSpace(query.Get("page"))
	limitRaw := strings.TrimSpace(query.Get("limit"))
	if pageRaw == "" && limitRaw == "" {
		return 1, 0, nil
	}

	page := 1
	limit := 50
	var err error

	if pageRaw != "" {
		page, err = parseIntPositivo(pageRaw, "page")
		if err != nil {
			return 0, 0, err
		}
	}

	if limitRaw != "" {
		limit, err = parseIntPositivo(limitRaw, "limit")
		if err != nil {
			return 0, 0, err
		}
	}

	return page, limit, nil
}

func parseIntPositivo(valor, campo string) (int, error) {
	numero, err := strconv.Atoi(valor)
	if err != nil || numero <= 0 {
		return 0, fmt.Errorf("parametro %s deve ser um inteiro positivo", campo)
	}
	return numero, nil
}

func nomeArquivoValidasJSON(nomeOriginal string) string {
	base := strings.TrimSpace(nomeOriginal)
	if base == "" {
		return "importacao-validas.json"
	}

	ext := filepath.Ext(base)
	base = strings.TrimSuffix(base, ext)
	if base == "" {
		base = "importacao"
	}

	return base + "-validas.json"
}
