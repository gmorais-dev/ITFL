package store

import (
	"testing"

	"desafio-jr1/backend/internal/importer"
)

func TestMemoryStorePaginaErrosSemQuebrarOrdem(t *testing.T) {
	t.Parallel()

	store := NewMemoryStore()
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
	store.AddResultado(importacao.ID, false, nil, &importer.LinhaErro{
		Linha:  4,
		Dados:  map[string]string{"origem": "SAO PAULO"},
		Motivo: importer.DuplicateLineError,
	})

	page1, ok := store.GetErrors(importacao.ID, 1, 2)
	if !ok {
		t.Fatalf("esperava encontrar a importacao")
	}
	if page1.Total != 3 || page1.Page != 1 || page1.Limit != 2 {
		t.Fatalf("metadados inesperados: %+v", page1)
	}
	if len(page1.Erros) != 2 {
		t.Fatalf("esperava 2 erros na primeira pagina, recebi %d", len(page1.Erros))
	}
	if page1.Erros[0].Linha != 2 || page1.Erros[1].Linha != 3 {
		t.Fatalf("ordem inesperada na primeira pagina: %+v", page1.Erros)
	}

	page2, ok := store.GetErrors(importacao.ID, 2, 2)
	if !ok {
		t.Fatalf("esperava encontrar a importacao")
	}
	if len(page2.Erros) != 1 {
		t.Fatalf("esperava 1 erro na segunda pagina, recebi %d", len(page2.Erros))
	}
	if page2.Erros[0].Linha != 4 {
		t.Fatalf("linha inesperada na segunda pagina: %+v", page2.Erros[0])
	}
}

func TestMemoryStoreGetImportRetornaSnapshotSeguro(t *testing.T) {
	t.Parallel()

	store := NewMemoryStore()
	importacao := store.CreateImport("fretes.csv")
	store.SetTotal(importacao.ID, 1)
	store.AddResultado(importacao.ID, true, &importer.LinhaValida{
		Linha: 2,
		Dados: map[string]string{"origem": "SAO PAULO"},
	}, nil)
	store.Complete(importacao.ID)

	snapshot, ok := store.GetImport(importacao.ID)
	if !ok {
		t.Fatalf("esperava encontrar a importacao")
	}
	if snapshot.Processadas != 1 || snapshot.Validas != 1 || snapshot.Status != importer.StatusConcluido {
		t.Fatalf("snapshot inesperado: %+v", snapshot)
	}
	if snapshot.FimEm == nil {
		t.Fatalf("esperava fim_em preenchido")
	}
}

func TestMemoryStoreGetValidRowsRetornaSnapshotSeguro(t *testing.T) {
	t.Parallel()

	store := NewMemoryStore()
	importacao := store.CreateImport("fretes.csv")
	store.SetTotal(importacao.ID, 2)
	store.AddResultado(importacao.ID, true, &importer.LinhaValida{
		Linha: 2,
		Dados: map[string]string{"origem": "SAO PAULO", "destino": "RIO"},
	}, nil)
	store.AddResultado(importacao.ID, true, &importer.LinhaValida{
		Linha: 3,
		Dados: map[string]string{"origem": "CURITIBA", "destino": "FLORIPA"},
	}, nil)

	validas, ok := store.GetValidRows(importacao.ID)
	if !ok {
		t.Fatalf("esperava encontrar a importacao")
	}
	if validas.Validas != 2 || len(validas.Linhas) != 2 {
		t.Fatalf("snapshot inesperado: %+v", validas)
	}
	if validas.Linhas[0].Linha != 2 || validas.Linhas[1].Linha != 3 {
		t.Fatalf("ordem inesperada nas linhas validas: %+v", validas.Linhas)
	}
}
