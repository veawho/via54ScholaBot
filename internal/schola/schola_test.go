package schola

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractKeywords(t *testing.T) {
	kw := extractKeywords("GLP-1 receptor agonists for weight management in adults")
	if len(kw) < 3 {
		t.Fatalf("expected >=3 keywords, got %v", kw)
	}
	joined := strings.ToLower(strings.Join(kw, " "))
	for _, want := range []string{"glp-1", "receptor", "agonists", "weight"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing keyword %q in %v", want, kw)
		}
	}
	kwCN := extractKeywords("比较司美格鲁肽与二甲双胍在糖尿病治疗中的疗效")
	if len(kwCN) < 3 {
		t.Fatalf("expected >=3 CN keywords, got %v", kwCN)
	}
}

func TestPlan(t *testing.T) {
	p := Plan(ResearchTask{Question: "What are the recent advances in CRISPR gene editing?", Scope: "academic"})
	if len(p.Steps) < 4 {
		t.Fatalf("expected >=4 steps, got %d", len(p.Steps))
	}
	if len(p.Sources) == 0 {
		t.Fatal("expected default sources")
	}
	for _, want := range []string{"pubmed", "openalex", "s2"} {
		found := false
		for _, s := range p.Sources {
			if s == want {
				found = true
			}
		}
		if !found {
			t.Errorf("expected source %q in plan", want)
		}
	}
}

func TestMemoryStore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mem.json")
	s := NewMemoryStore(path)
	if _, err := s.Save(MemoryEntry{Level: "project", Project: "p1", Title: "CRISPR 综述", Content: "证据 3 条"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Save(MemoryEntry{Level: "longterm", Title: "用户偏好：中文优先"}); err != nil {
		t.Fatal(err)
	}
	// 同 title 去重覆盖
	if _, err := s.Save(MemoryEntry{Level: "project", Project: "p1", Title: "CRISPR 综述", Content: "证据 5 条"}); err != nil {
		t.Fatal(err)
	}
	got := s.List("project", "", 10)
	if len(got) != 1 {
		t.Fatalf("expected 1 project entry after dedupe, got %d", len(got))
	}
	if got[0].Content != "证据 5 条" {
		t.Errorf("expected updated content, got %q", got[0].Content)
	}
	c := s.Count()
	if c["project"] != 1 || c["longterm"] != 1 {
		t.Errorf("unexpected counts: %v", c)
	}
	ok, err := s.Forget(got[0].ID)
	if err != nil || !ok {
		t.Fatalf("forget failed: %v %v", ok, err)
	}
	if len(s.List("project", "", 10)) != 0 {
		t.Error("expected project list empty after forget")
	}
	// 重开持久化验证
	s2 := NewMemoryStore(path)
	if len(s2.List("longterm", "", 10)) != 1 {
		t.Error("expected longterm entry persisted")
	}
}

// mockHTTPSource 用 httptest 模拟学术源
func mockHTTPSource(t *testing.T, handler http.HandlerFunc) (map[string]Source, string) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	reg := NewSourceRegistry(srv.Client())
	return reg, srv.URL
}

func TestOpenAlexSource(t *testing.T) {
	reg, base := mockHTTPSource(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"results": []map[string]interface{}{
				{
					"title": "A Study on GLP-1 Agonists", "publication_year": 2025,
					"doi": "10.1000/x", "cited_by_count": 42,
					"authorships": []map[string]interface{}{
						{"author": map[string]interface{}{"display_name": "Alice Chen"}},
					},
					"primary_location": map[string]interface{}{"source": map[string]interface{}{"display_name": "Nature"}},
				},
			},
		})
	})
	src := reg["openalex"]
	if src == nil {
		t.Fatal("openalex source missing")
	}
	src.(*httpSource).base = base
	hits, err := src.Search(context.Background(), "GLP-1", SearchOptions{Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("expected 1 hit, got %d", len(hits))
	}
	h := hits[0]
	if !strings.Contains(h.Title, "GLP-1") || h.Year != "2025" || h.Citations != 42 {
		t.Errorf("unexpected hit: %+v", h)
	}
}

func TestS2Source(t *testing.T) {
	reg, base := mockHTTPSource(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]interface{}{
				{
					"title": "Semantic Scholar Paper", "year": 2024,
					"authors": []map[string]interface{}{{"name": "Bob Li"}},
					"venue":   "ACL", "externalIds": map[string]interface{}{"DOI": "10.2000/abc"},
					"citationCount": 7, "abstract": "A short abstract.",
				},
			},
		})
	})
	src := reg["s2"]
	src.(*httpSource).base = base
	hits, err := src.Search(context.Background(), "NLP", SearchOptions{Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].DOI != "10.2000/abc" {
		t.Fatalf("unexpected s2 hits: %+v", hits)
	}
}

func TestDedupe(t *testing.T) {
	hits := []SourceHit{
		{Title: "Deep Learning for Science", Source: "openalex", Citations: 100, DOI: "10.1/a"},
		{Title: "Deep Learning  for Science", Source: "s2", Citations: 3, DOI: "10.2/b"},
		{Title: "Another Paper", Source: "arxiv", DOI: "10.3/c"},
	}
	out := Dedupe(hits, 10)
	if len(out) != 2 {
		t.Fatalf("expected 2 after dedupe, got %d: %+v", len(out), out)
	}
	if out[0].Source != "openalex" {
		t.Errorf("expected higher-citation duplicate to win, got %s", out[0].Source)
	}
}

func TestRenderMarkdown(t *testing.T) {
	r := &ResearchReport{Title: "CRISPR 研究", Summary: "摘要", Lang: "zh",
		Evidence: []SourceHit{{Title: "Paper A", Source: "openalex", Year: "2025", Venue: "Nature"}}}
	md := RenderMarkdown(r)
	for _, want := range []string{"CRISPR 研究", "摘要", "Paper A", "via54ScholaBot"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown missing %q", want)
		}
	}
	if !strings.Contains(md, "每一则被证实的证据") {
		t.Errorf("expected poetic quote in zh report")
	}
}

func TestSkills(t *testing.T) {
	s := NewSkills()
	list := s.List()
	if len(list) < 4 {
		t.Fatalf("expected >=4 skills, got %d", len(list))
	}
	if _, ok := s.Get("lit-scan"); !ok {
		t.Error("expected lit-scan skill")
	}
	out, err := s.Run("lit-scan", []SourceHit{{Title: "P", Source: "s", Year: "2025"}})
	if err != nil || !strings.Contains(out, "输入证据 1 条") {
		t.Errorf("skill run failed: %v %q", err, out)
	}
}

func TestModelRouterUnconfigured(t *testing.T) {
	old := os.Getenv("SCHOLA_DEEPSEEK_API_KEY")
	os.Unsetenv("SCHOLA_DEEPSEEK_API_KEY")
	defer os.Setenv("SCHOLA_DEEPSEEK_API_KEY", old)
	r := NewModelRouter("SCHOLA")
	if len(r.Available()) != 0 {
		t.Errorf("expected no available providers without keys, got %v", r.Available())
	}
	_, err := r.Chat(context.Background(), "deepseek", []ChatMessage{{Role: "user", Content: "hi"}}, "zh")
	if err == nil {
		t.Error("expected error when provider unconfigured")
	}
	_ = fmt.Sprint()
}

func TestPubMedSource(t *testing.T) {
	reg, base := mockHTTPSource(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "esearch.fcgi") {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"esearchresult": map[string]interface{}{"IdList": []string{"12345678"}},
			})
			return
		}
		if r.URL.Query().Get("retmode") != "json" {
			t.Errorf("expected pubmed esummary retmode=json, got %q", r.URL.Query().Get("retmode"))
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"result": map[string]interface{}{
				"uids": []string{"12345678"},
				"12345678": map[string]interface{}{
					"uid":        "12345678",
					"title":      "Efficacy of Semaglutide in Adults.",
					"pubdate":    "2025 Mar",
					"source":     "NEJM",
					"authors":    []map[string]interface{}{{"name": "Smith J"}},
					"articleids": []map[string]interface{}{{"idtype": "doi", "value": "10.1056/NEJMoa1234"}},
				},
			},
		})
	})
	src := reg["pubmed"]
	src.(*httpSource).base = base
	hits, err := src.Search(context.Background(), "semaglutide", SearchOptions{Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].DOI != "10.1056/NEJMoa1234" || hits[0].Year != "2025" || hits[0].Venue != "NEJM" {
		t.Fatalf("unexpected pubmed hits: %+v", hits)
	}
}

func TestCrossrefSource(t *testing.T) {
	reg, base := mockHTTPSource(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": map[string]interface{}{
				"items": []map[string]interface{}{
					{
						"title":                  []string{"Bayesian MMM Benchmark"},
						"container-title":        []string{"JMLR"},
						"DOI":                    "10.5555/mmm2026",
						"is-referenced-by-count": 88,
						"published":              map[string]interface{}{"date-parts": [][]int{{2026, 2, 1}}},
						"author":                 []map[string]interface{}{{"given": "Ada", "family": "Lovelace"}},
					},
				},
			},
		})
	})
	src := reg["crossref"]
	src.(*httpSource).base = base
	hits, err := src.Search(context.Background(), "mmm", SearchOptions{Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Citations != 88 || hits[0].DOI != "10.5555/mmm2026" || hits[0].Year != "2026" {
		t.Fatalf("unexpected crossref hits: %+v", hits)
	}
}

func TestOpenFDASource(t *testing.T) {
	reg, base := mockHTTPSource(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"results":[{"receivedate":"20260401","seriousnessdeath":"1","patient":{"patientonsetage":"54"}}]}`))
	})
	src := reg["openfda"]
	src.(*httpSource).base = base
	hits, err := src.Search(context.Background(), "Ozempic", SearchOptions{Limit: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Year != "2026" {
		t.Fatalf("unexpected openfda hits: %+v", hits)
	}
}

func TestSECSource(t *testing.T) {
	reg, base := mockHTTPSource(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/atom+xml")
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <entry>
    <title>10-K - Annual report [Section 13 and 15(d)]</title>
    <updated>2026-02-15T00:00:00-05:00</updated>
    <link rel="alternate" href="https://www.sec.gov/Archives/edgar/data/1/filing.htm"/>
    <content type="text/xml">
      <company-name>ACME BIO INC</company-name>
      <filing-type>10-K</filing-type>
      <filing-date>2026-02-15</filing-date>
      <filing-href>https://www.sec.gov/Archives/edgar/data/1/index.htm</filing-href>
    </content>
  </entry>
</feed>`))
	})
	src := reg["sec"]
	src.(*httpSource).base = base
	hits, err := src.Search(context.Background(), "ACME", SearchOptions{Limit: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Year != "2026" || !strings.Contains(hits[0].Title, "ACME BIO INC") || !strings.Contains(hits[0].URL, "sec.gov") {
		t.Fatalf("unexpected sec hits: %+v", hits)
	}
}

func TestBuildClinicalTrialsMock(t *testing.T) {
	reg, base := mockHTTPSource(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/api/v2/studies") {
			t.Errorf("unexpected clinicaltrials path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
  "studies": [{
    "protocolSection": {
      "identificationModule": {"nctId": "NCT01234567", "briefTitle": "Semaglutide Outcomes Trial"},
      "statusModule": {"overallStatus": "RECRUITING", "startDateStruct": {"date": "2026-01-10"}},
      "designModule": {"phases": ["PHASE3"]},
      "descriptionModule": {"briefSummary": "Randomized phase 3 trial."}
    }
  }]
}`))
	})
	src := reg["clinicaltrials"]
	if src == nil {
		t.Fatal("clinicaltrials source missing")
	}
	src.(*httpSource).base = base
	hits, err := src.Search(context.Background(), "semaglutide", SearchOptions{Limit: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("expected 1 clinicaltrials hit, got %d", len(hits))
	}
	h := hits[0]
	if h.Source != "clinicaltrials" || h.Year != "2026" || !strings.Contains(h.Title, "NCT01234567") || !strings.Contains(h.Venue, "PHASE3") || !strings.Contains(h.URL, "NCT01234567") {
		t.Fatalf("unexpected clinicaltrials hit: %+v", h)
	}
}

func TestServeMCPHandshakeAndTools(t *testing.T) {
	reg, base := mockHTTPSource(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
  "studies": [{
    "protocolSection": {
      "identificationModule": {"nctId": "NCT99999999", "briefTitle": "AI Oncology Trial"},
      "statusModule": {"overallStatus": "ACTIVE", "startDateStruct": {"date": "2026-05-01"}},
      "designModule": {"phases": ["PHASE2"]},
      "descriptionModule": {"briefSummary": "Mocked study."}
    }
  }]
}`))
	})
	reg["clinicaltrials"].(*httpSource).base = base
	orch := &Orchestrator{Sources: reg, Mem: NewMemoryStore(filepath.Join(t.TempDir(), "mem.json")), Router: NewModelRouter("SCHOLA")}

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"0.1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"schola_sources","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"schola_report","arguments":{"query":"oncology","sources":["clinicaltrials"],"limit":2}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := ServeMCP(context.Background(), strings.NewReader(input), &out, orch); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 JSON-RPC responses (notification skipped), got %d: %s", len(lines), out.String())
	}

	var initResp, listResp, srcResp, repResp struct {
		ID     int            `json:"id"`
		Result map[string]any `json:"result"`
		Error  any            `json:"error"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &initResp); err != nil || initResp.Error != nil || initResp.ID != 1 {
		t.Fatalf("bad init response: %s (%v)", lines[0], err)
	}
	if err := json.Unmarshal([]byte(lines[1]), &listResp); err != nil || listResp.Error != nil || listResp.ID != 2 {
		t.Fatalf("bad list response: %s (%v)", lines[1], err)
	}
	tools, _ := listResp.Result["tools"].([]any)
	if len(tools) != 5 {
		t.Fatalf("expected 5 MCP tools, got %d", len(tools))
	}
	if err := json.Unmarshal([]byte(lines[2]), &srcResp); err != nil || !strings.Contains(lines[2], "clinicaltrials") {
		t.Fatalf("bad schola_sources response: %s (%v)", lines[2], err)
	}
	if err := json.Unmarshal([]byte(lines[3]), &repResp); err != nil || !strings.Contains(lines[3], "NCT99999999") {
		t.Fatalf("bad schola_report response: %s (%v)", lines[3], err)
	}
}
