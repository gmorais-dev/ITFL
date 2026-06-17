package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"desafio-jr1/backend/internal/handler"
	"desafio-jr1/backend/internal/importer"
	"desafio-jr1/backend/internal/store"
)

func main() {
	porta := getenv("PORT", "8080")
	workers := getenvInt("WORKERS", 20)

	memoryStore := store.NewMemoryStore()
	processor := importer.NewProcessor(memoryStore, workers)
	importHandler := handler.NewImportHandler(memoryStore, processor)

	mux := http.NewServeMux()
	importHandler.Register(mux)

	server := &http.Server{
		Addr:              ":" + porta,
		Handler:           corsMiddleware(loggingMiddleware(mux)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	log.Printf("backend ouvindo na porta %s com %d workers", porta, workers)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("falha ao iniciar servidor: %v", err)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(inicio))
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func getenv(chave, valorPadrao string) string {
	valor := os.Getenv(chave)
	if valor == "" {
		return valorPadrao
	}
	return valor
}

func getenvInt(chave string, valorPadrao int) int {
	valor := os.Getenv(chave)
	if valor == "" {
		return valorPadrao
	}

	convertido, err := strconv.Atoi(valor)
	if err != nil || convertido <= 0 {
		return valorPadrao
	}

	return convertido
}
