package encode

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testServer(t *testing.T, mux *http.ServeMux) (*httptest.Server, *Client) {
	t.Helper()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 0
	return srv, NewClient(cfg)
}

func TestSearchExperiments(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/search/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/json" {
			http.Error(w, "missing Accept header", http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("type") != "Experiment" {
			http.Error(w, "wrong type", http.StatusBadRequest)
			return
		}
		we := wireExperiment{
			ID:               "/experiments/ENCSR961MEG/",
			Accession:        "ENCSR961MEG",
			AssayTitle:       "Hi-C",
			AssayTermName:    "Hi-C",
			BiosampleSummary: "GM12878",
			Status:           "released",
			DateReleased:     "2020-01-15",
		}
		raw, _ := json.Marshal(we)
		resp := wireSearchResp{
			Total: 28642,
			Graph: []json.RawMessage{raw},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})
	_, client := testServer(t, mux)

	exps, total, err := client.SearchExperiments(context.Background(), "", "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 28642 {
		t.Errorf("total = %d, want 28642", total)
	}
	if len(exps) != 1 {
		t.Fatalf("len = %d, want 1", len(exps))
	}
	e := exps[0]
	if e.ID != "ENCSR961MEG" {
		t.Errorf("ID = %q, want ENCSR961MEG", e.ID)
	}
	if e.Accession != "ENCSR961MEG" {
		t.Errorf("Accession = %q, want ENCSR961MEG", e.Accession)
	}
	if e.AssayTitle != "Hi-C" {
		t.Errorf("AssayTitle = %q, want Hi-C", e.AssayTitle)
	}
	if e.Biosample != "GM12878" {
		t.Errorf("Biosample = %q, want GM12878", e.Biosample)
	}
	if e.Status != "released" {
		t.Errorf("Status = %q, want released", e.Status)
	}
}

func TestSearchExperimentsWithFilters(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/search/", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("assay_title") != "ChIP-seq" {
			http.Error(w, "wrong assay_title", http.StatusBadRequest)
			return
		}
		if q.Get("status") != "released" {
			http.Error(w, "wrong status", http.StatusBadRequest)
			return
		}
		resp := wireSearchResp{Total: 5, Graph: []json.RawMessage{}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})
	_, client := testServer(t, mux)

	exps, total, err := client.SearchExperiments(context.Background(), "ChIP-seq", "released", 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 5 {
		t.Errorf("total = %d, want 5", total)
	}
	if len(exps) != 0 {
		t.Errorf("len = %d, want 0", len(exps))
	}
}

func TestSearchFiles(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/search/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/json" {
			http.Error(w, "missing Accept header", http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("type") != "File" {
			http.Error(w, "wrong type", http.StatusBadRequest)
			return
		}
		wf := wireFile{
			ID:          "/files/ENCFF001REG/",
			Accession:   "ENCFF001REG",
			FileType:    "bam",
			OutputType:  "alignments",
			FileSize:    1234567890,
			Status:      "released",
			DateCreated: "2021-03-10",
		}
		raw, _ := json.Marshal(wf)
		resp := wireSearchResp{
			Total: 1600000,
			Graph: []json.RawMessage{raw},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})
	_, client := testServer(t, mux)

	files, total, err := client.SearchFiles(context.Background(), "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1600000 {
		t.Errorf("total = %d, want 1600000", total)
	}
	if len(files) != 1 {
		t.Fatalf("len = %d, want 1", len(files))
	}
	f := files[0]
	if f.ID != "ENCFF001REG" {
		t.Errorf("ID = %q, want ENCFF001REG", f.ID)
	}
	if f.FileType != "bam" {
		t.Errorf("FileType = %q, want bam", f.FileType)
	}
	if f.OutputType != "alignments" {
		t.Errorf("OutputType = %q, want alignments", f.OutputType)
	}
	if f.FileSize != 1234567890 {
		t.Errorf("FileSize = %d, want 1234567890", f.FileSize)
	}
}

func TestSearchFilesWithType(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/search/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("file_type") != "fastq" {
			http.Error(w, "wrong file_type", http.StatusBadRequest)
			return
		}
		resp := wireSearchResp{Total: 200, Graph: []json.RawMessage{}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})
	_, client := testServer(t, mux)

	files, total, err := client.SearchFiles(context.Background(), "fastq", 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 200 {
		t.Errorf("total = %d, want 200", total)
	}
	if len(files) != 0 {
		t.Errorf("len = %d, want 0", len(files))
	}
}

func TestGetExperiment(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/ENCSR961MEG", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("format") != "json" {
			http.Error(w, "missing format=json", http.StatusBadRequest)
			return
		}
		if r.Header.Get("Accept") != "application/json" {
			http.Error(w, "missing Accept header", http.StatusBadRequest)
			return
		}
		we := wireExperiment{
			ID:               "/experiments/ENCSR961MEG/",
			Accession:        "ENCSR961MEG",
			AssayTitle:       "Hi-C",
			AssayTermName:    "Hi-C",
			BiosampleSummary: "GM12878, endoderm",
			Status:           "released",
			DateReleased:     "2020-01-15",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(we)
	})
	_, client := testServer(t, mux)

	e, err := client.GetExperiment(context.Background(), "ENCSR961MEG")
	if err != nil {
		t.Fatal(err)
	}
	if e.ID != "ENCSR961MEG" {
		t.Errorf("ID = %q, want ENCSR961MEG", e.ID)
	}
	if e.Accession != "ENCSR961MEG" {
		t.Errorf("Accession = %q, want ENCSR961MEG", e.Accession)
	}
	if e.AssayTitle != "Hi-C" {
		t.Errorf("AssayTitle = %q, want Hi-C", e.AssayTitle)
	}
	if e.Biosample != "GM12878, endoderm" {
		t.Errorf("Biosample = %q, want GM12878, endoderm", e.Biosample)
	}
	if e.Released != "2020-01-15" {
		t.Errorf("Released = %q, want 2020-01-15", e.Released)
	}
}

func TestGetExperimentNotFound(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/ENCSR000BAD", func(w http.ResponseWriter, r *http.Request) {
		// Return empty accession to simulate not found
		we := wireExperiment{}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(we)
	})
	_, client := testServer(t, mux)

	_, err := client.GetExperiment(context.Background(), "ENCSR000BAD")
	if err == nil {
		t.Error("expected error for not-found experiment, got nil")
	}
}
