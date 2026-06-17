package importer

import "testing"

func TestCSVReaderContaLinhasValidas(t *testing.T) {
	t.Parallel()

	reader := NewCSVReader()
	total, err := reader.CountRows([]byte("origem,destino,peso_min,peso_max,valor\nA,B,0,1,10\nC,D,1,2,20\n"))
	if err != nil {
		t.Fatalf("nao esperava erro, recebi %v", err)
	}
	if total != 2 {
		t.Fatalf("esperava 2 linhas, recebi %d", total)
	}
}

func TestCSVReaderStreamJobsRetornaJobsEmOrdem(t *testing.T) {
	t.Parallel()

	reader := NewCSVReader()
	jobsCh, errCh := reader.StreamJobs([]byte("origem,destino,peso_min,peso_max,valor\nA,B,0,1,10\nC,D,1,2,20\n"))

	jobs := make([]Job, 0, 2)
	for job := range jobsCh {
		jobs = append(jobs, job)
	}

	if err := <-errCh; err != nil {
		t.Fatalf("nao esperava erro, recebi %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("esperava 2 jobs, recebi %d", len(jobs))
	}
	if jobs[0].Linha != firstCSVDataLine || jobs[1].Linha != firstCSVDataLine+1 {
		t.Fatalf("linhas inesperadas: %+v", jobs)
	}
}

func TestCSVReaderReprovaCabecalhoInvalido(t *testing.T) {
	t.Parallel()

	reader := NewCSVReader()
	_, err := reader.CountRows([]byte("origem,destino,peso_min,valor\nA,B,0,10\n"))
	if err == nil {
		t.Fatalf("esperava erro de cabecalho invalido")
	}
}
