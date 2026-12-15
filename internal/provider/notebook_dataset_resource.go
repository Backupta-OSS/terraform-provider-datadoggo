package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &NotebookDatasetResource{}
var _ resource.ResourceWithConfigure = &NotebookDatasetResource{}
var _ resource.ResourceWithImportState = &NotebookDatasetResource{}

const publishedDatasetType = "notebooks_published_datasets"

// NewNotebookDatasetResource returns a new NotebookDatasetResource.
func NewNotebookDatasetResource() resource.Resource {
	return &NotebookDatasetResource{}
}

// NotebookDatasetResource manages a notebook's published dataset, the object a dashboard widget queries.
type NotebookDatasetResource struct {
	clients *DatadogClients
}

// NotebookDatasetResourceModel is the Terraform model of a published dataset.
type NotebookDatasetResourceModel struct {
	ID          types.String `tfsdk:"id"`
	DatasetID   types.String `tfsdk:"dataset_id"`
	NotebookID  types.Int64  `tfsdk:"notebook_id"`
	CellID      types.String `tfsdk:"cell_id"`
	Title       types.String `tfsdk:"title"`
	Description types.String `tfsdk:"description"`
	Columns     types.String `tfsdk:"columns"`
	Cells       types.String `tfsdk:"cells"`
}

// datasetAttributes is what the API keeps on a published dataset.
type datasetAttributes struct {
	NotebookID  int64           `json:"notebook_id"`
	CellID      string          `json:"cell_id"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Columns     json.RawMessage `json:"columns"`
	Cells       json.RawMessage `json:"cells,omitempty"`
	DatasetID   string          `json:"dataset_id,omitempty"`
}

type datasetData struct {
	ID         string            `json:"id,omitempty"`
	Type       string            `json:"type"`
	Attributes datasetAttributes `json:"attributes"`
}

func (r *NotebookDatasetResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_notebook_dataset"
}

func (r *NotebookDatasetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Publishes notebook cells as a dataset that dashboard widgets can query. Uses Datadog's internal `/api/ui/notebooks/datasets` endpoints, which the public API does not cover and Datadog may change without notice.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Dataset UUID assigned by Datadog.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"dataset_id": schema.StringAttribute{
				MarkdownDescription: "The value a dashboard widget puts in `dataset_id` (with `dataset_provider = \"notebook_cell\"`).",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"notebook_id": schema.Int64Attribute{
				MarkdownDescription: "ID of the notebook the dataset is published from.",
				Required:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"cell_id": schema.StringAttribute{
				MarkdownDescription: "ID, among `cells`, of the cell whose result is published.",
				Required:            true,
			},
			"title": schema.StringAttribute{
				MarkdownDescription: "Dataset title shown in the dashboard widget editor.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Dataset description.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"columns": schema.StringAttribute{
				MarkdownDescription: "JSON-encoded list of `{name, type}` columns the dataset exposes.",
				Required:            true,
				Validators:          []validator.String{jsonValidator{}},
			},
			"cells": schema.StringAttribute{
				MarkdownDescription: "JSON-encoded list of the cells the dataset is computed from (`{id, type, attributes}`), the published cell and every cell it reads from.",
				Required:            true,
				Validators:          []validator.String{jsonValidator{}},
			},
		},
	}
}

func (r *NotebookDatasetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	clients, ok := req.ProviderData.(*DatadogClients)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *DatadogClients, got: %T.", req.ProviderData))
		return
	}
	r.clients = clients
}

func (r *NotebookDatasetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data NotebookDatasetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body, err := datasetRequestBody(data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid dataset", err.Error())
		return
	}
	out, _, err := r.call(ctx, http.MethodPost, "/api/ui/notebooks/datasets", body)
	if err != nil {
		resp.Diagnostics.AddError("Error creating notebook dataset", err.Error())
		return
	}
	var created struct {
		Data datasetData `json:"data"`
	}
	if err := json.Unmarshal(out, &created); err != nil {
		resp.Diagnostics.AddError("Error reading the created notebook dataset", err.Error())
		return
	}
	if created.Data.ID == "" || created.Data.Attributes.DatasetID == "" {
		resp.Diagnostics.AddError("Error reading the created notebook dataset", fmt.Sprintf("the response has no id or dataset_id: %s", out))
		return
	}
	data.ID = types.StringValue(created.Data.ID)
	data.DatasetID = types.StringValue(created.Data.Attributes.DatasetID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NotebookDatasetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data NotebookDatasetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	found, err := r.find(ctx, data.NotebookID.ValueInt64(), data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading notebook dataset", err.Error())
		return
	}
	if found == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	a := found.Attributes
	data.DatasetID = types.StringValue(a.DatasetID)
	data.CellID = types.StringValue(a.CellID)
	data.Title = types.StringValue(a.Title)
	data.Description = types.StringValue(a.Description)
	data.Columns = types.StringValue(keepIfSameJSON(data.Columns.ValueString(), a.Columns))
	data.Cells = types.StringValue(keepIfSameJSON(data.Cells.ValueString(), a.Cells))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NotebookDatasetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data NotebookDatasetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body, err := datasetRequestBody(data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid dataset", err.Error())
		return
	}
	if _, _, err := r.call(ctx, http.MethodPut, "/api/ui/notebooks/datasets/"+url.PathEscape(data.ID.ValueString()), body); err != nil {
		resp.Diagnostics.AddError("Error updating notebook dataset", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NotebookDatasetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data NotebookDatasetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, httpResp, err := r.call(ctx, http.MethodDelete, "/api/ui/notebooks/datasets/"+url.PathEscape(data.ID.ValueString()), nil)
	if err != nil && (httpResp == nil || httpResp.StatusCode != http.StatusNotFound) {
		resp.Diagnostics.AddError("Error deleting notebook dataset", err.Error())
	}
}

// ImportState takes `<notebook_id>:<dataset uuid>`, since datasets are only listed per notebook.
func (r *NotebookDatasetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	nb, id, ok := strings.Cut(req.ID, ":")
	notebookID, err := strconv.ParseInt(nb, 10, 64)
	if !ok || err != nil || id == "" {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("expected <notebook_id>:<dataset uuid>, got %q", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("notebook_id"), notebookID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

// find returns the notebook's dataset with this id, or nil when it no longer exists.
func (r *NotebookDatasetResource) find(ctx context.Context, notebookID int64, id string) (*datasetData, error) {
	out, httpResp, err := r.call(ctx, http.MethodGet, fmt.Sprintf("/api/ui/notebooks/%d/datasets", notebookID), nil)
	if err != nil {
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			return nil, nil
		}
		return nil, err
	}
	var list struct {
		Data []datasetData `json:"data"`
	}
	if err := json.Unmarshal(out, &list); err != nil {
		return nil, fmt.Errorf("failed to decode notebook datasets: %w", err)
	}
	for i := range list.Data {
		if list.Data[i].ID == id {
			return &list.Data[i], nil
		}
	}
	return nil, nil
}

// call sends an authenticated request through the SDK client, which has no typed method for /api/ui.
func (r *NotebookDatasetResource) call(ctx context.Context, method, apiPath string, body interface{}) ([]byte, *http.Response, error) {
	var out []byte
	send := func() (*http.Response, error) {
		c := r.clients.NotebooksAPI.Client
		apiCtx := r.clients.Authenticate(ctx)
		base, err := c.Cfg.ServerURLWithContext(apiCtx, "")
		if err != nil {
			return nil, err
		}
		headers := map[string]string{"Accept": "application/json"}
		if body != nil {
			headers["Content-Type"] = "application/json"
		}
		if c.Cfg.DelegatedTokenConfig != nil {
			if err := datadog.UseDelegatedTokenAuth(apiCtx, &headers, c.Cfg.DelegatedTokenConfig); err != nil {
				return nil, err
			}
		} else {
			datadog.SetAuthKeys(apiCtx, &headers, [2]string{"apiKeyAuth", "DD-API-KEY"}, [2]string{"appKeyAuth", "DD-APPLICATION-KEY"})
		}
		req, err := c.PrepareRequest(apiCtx, base+apiPath, method, body, headers, url.Values{}, url.Values{}, nil)
		if err != nil {
			return nil, err
		}
		hr, err := c.CallAPI(req)
		if err != nil || hr == nil {
			return hr, err
		}
		out, err = datadog.ReadBody(hr)
		if err != nil {
			return hr, err
		}
		if hr.StatusCode >= 300 {
			return hr, fmt.Errorf("%s %s: %s: %s", method, apiPath, hr.Status, bytes.TrimSpace(out))
		}
		return hr, nil
	}
	// a POST the server already stored would be created twice by a retry
	if method == http.MethodPost {
		httpResp, err := send()
		return out, httpResp, err
	}
	httpResp, err := callWithRetry(ctx, send)
	return out, httpResp, err
}

// datasetRequestBody builds the JSON:API document the UI sends: the cells go in `included`, referenced from `relationships`.
func datasetRequestBody(data NotebookDatasetResourceModel) (map[string]interface{}, error) {
	var cells []map[string]interface{}
	if err := json.Unmarshal([]byte(data.Cells.ValueString()), &cells); err != nil {
		return nil, fmt.Errorf("cells is not a JSON list of objects: %w", err)
	}
	refs := make([]map[string]interface{}, len(cells))
	published := false
	for i, c := range cells {
		id, _ := c["id"].(string)
		if id == "" {
			return nil, fmt.Errorf("cells[%d] has no id", i)
		}
		published = published || id == data.CellID.ValueString()
		refs[i] = map[string]interface{}{"type": "notebook_cells", "id": id}
	}
	if !published {
		return nil, fmt.Errorf("cell_id %q is not one of the cells", data.CellID.ValueString())
	}
	return map[string]interface{}{
		"data": map[string]interface{}{
			"type": publishedDatasetType,
			"attributes": datasetAttributes{
				NotebookID:  data.NotebookID.ValueInt64(),
				CellID:      data.CellID.ValueString(),
				Title:       data.Title.ValueString(),
				Description: data.Description.ValueString(),
				Columns:     json.RawMessage(data.Columns.ValueString()),
			},
			"relationships": map[string]interface{}{"cells": map[string]interface{}{"data": refs}},
		},
		"included": cells,
	}, nil
}

// keepIfSameJSON keeps the configured string when the API returns the same JSON, so formatting never shows as a diff.
func keepIfSameJSON(configured string, api json.RawMessage) string {
	// an absent field is not a change
	if t := bytes.TrimSpace(api); len(t) == 0 || string(t) == "null" {
		return configured
	}
	var a, b interface{}
	if json.Unmarshal([]byte(configured), &a) == nil && json.Unmarshal(api, &b) == nil {
		ja, _ := json.Marshal(a)
		jb, _ := json.Marshal(b)
		if bytes.Equal(ja, jb) {
			return configured
		}
	}
	return string(api)
}
