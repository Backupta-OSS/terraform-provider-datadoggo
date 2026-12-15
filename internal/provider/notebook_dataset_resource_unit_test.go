package provider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	datadogV1 "github.com/DataDog/datadog-api-client-go/v2/api/datadogV1"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func datasetModel(cellID string) NotebookDatasetResourceModel {
	return NotebookDatasetResourceModel{
		NotebookID:  types.Int64Value(285132),
		CellID:      types.StringValue(cellID),
		Title:       types.StringValue("OpenSearch free storage percent"),
		Description: types.StringValue(""),
		Columns:     types.StringValue(`[{"name":"free_storage_percent","type":"int64"}]`),
		Cells:       types.StringValue(`[{"id":"src","type":"notebook_cells","attributes":{"definition":{"type":"analysis_sql"}}},{"id":"pub","type":"notebook_cells","attributes":{"definition":{"type":"analysis_transformation"}}}]`),
	}
}

func TestDatasetRequestBody(t *testing.T) {
	body, err := datasetRequestBody(datasetModel("pub"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	b, _ := json.Marshal(body)
	var got struct {
		Data struct {
			Type          string `json:"type"`
			Attributes    map[string]interface{}
			Relationships struct {
				Cells struct {
					Data []map[string]string `json:"data"`
				} `json:"cells"`
			} `json:"relationships"`
		} `json:"data"`
		Included []map[string]interface{} `json:"included"`
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("body is not valid JSON: %v", err)
	}
	if got.Data.Type != publishedDatasetType || got.Data.Attributes["cell_id"] != "pub" || got.Data.Attributes["notebook_id"] != float64(285132) {
		t.Fatalf("unexpected data: %s", b)
	}
	refs := got.Data.Relationships.Cells.Data
	if len(refs) != 2 || refs[0]["id"] != "src" || refs[1]["type"] != "notebook_cells" || len(got.Included) != 2 {
		t.Fatalf("unexpected cells: %s", b)
	}
}

func TestDatasetRequestBodyRejectsUnknownCell(t *testing.T) {
	if _, err := datasetRequestBody(datasetModel("missing")); err == nil {
		t.Fatal("expected an error for a cell_id that is not among the cells")
	}
}

func TestKeepIfSameJSON(t *testing.T) {
	if got := keepIfSameJSON(`[ {"a": 1} ]`, json.RawMessage(`[{"a":1}]`)); got != `[ {"a": 1} ]` {
		t.Fatalf("same JSON should keep the configured string, got %q", got)
	}
	if got := keepIfSameJSON(`[{"a":1}]`, json.RawMessage(`[{"a":2}]`)); got != `[{"a":2}]` {
		t.Fatalf("different JSON should take the API's, got %q", got)
	}
	if got := keepIfSameJSON(`[{"a":1}]`, nil); got != `[{"a":1}]` {
		t.Fatalf("an absent field should keep the configured string, got %q", got)
	}
}

func TestDatasetCallAndFind(t *testing.T) {
	var gotKey, gotMethod, gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey, gotMethod, gotPath = r.Header.Get("DD-API-KEY"), r.Method, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost:
			_, _ = w.Write([]byte(`{"data":{"id":"uuid-1","type":"notebooks_published_datasets","attributes":{"dataset_id":"ZHM="}}}`))
		case r.URL.Path == "/api/ui/notebooks/404/datasets":
			w.WriteHeader(http.StatusNotFound)
		default:
			_, _ = w.Write([]byte(`{"data":[{"id":"other","type":"notebooks_published_datasets","attributes":{}},{"id":"uuid-1","type":"notebooks_published_datasets","attributes":{"cell_id":"pub","dataset_id":"ZHM="}}]}`))
		}
	}))
	defer srv.Close()

	cfg := datadog.NewConfiguration()
	cfg.Servers = datadog.ServerConfigurations{{URL: srv.URL}}
	r := &NotebookDatasetResource{clients: &DatadogClients{
		NotebooksAPI: datadogV1.NewNotebooksApi(datadog.NewAPIClient(cfg)),
		APIKeys:      map[string]datadog.APIKey{"apiKeyAuth": {Key: "k"}, "appKeyAuth": {Key: "a"}},
	}}
	ctx := context.Background()

	body, _ := datasetRequestBody(datasetModel("pub"))
	out, _, err := r.call(ctx, http.MethodPost, "/api/ui/notebooks/datasets", body)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if gotKey != "k" || gotMethod != http.MethodPost || gotPath != "/api/ui/notebooks/datasets" || len(gotBody) == 0 {
		t.Fatalf("unexpected request: key=%q %s %s body=%q", gotKey, gotMethod, gotPath, gotBody)
	}
	if !json.Valid(out) {
		t.Fatalf("response is not JSON: %s", out)
	}

	posts := 0
	fail := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		posts++
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer fail.Close()
	failCfg := datadog.NewConfiguration()
	failCfg.Servers = datadog.ServerConfigurations{{URL: fail.URL}}
	once := &NotebookDatasetResource{clients: &DatadogClients{NotebooksAPI: datadogV1.NewNotebooksApi(datadog.NewAPIClient(failCfg))}}
	if _, _, err := once.call(ctx, http.MethodPost, "/api/ui/notebooks/datasets", body); err == nil || posts != 1 {
		t.Fatalf("a failed POST must be sent once and fail, got %d sends, err %v", posts, err)
	}

	found, err := r.find(ctx, 285132, "uuid-1")
	if err != nil || found == nil || found.Attributes.DatasetID != "ZHM=" {
		t.Fatalf("find: %v %+v", err, found)
	}
	if found, err := r.find(ctx, 404, "uuid-1"); err != nil || found != nil {
		t.Fatalf("a missing notebook should read as gone: %v %+v", err, found)
	}
}
