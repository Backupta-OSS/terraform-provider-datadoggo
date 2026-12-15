resource "datadoggo_notebook_dataset" "free_storage" {
  notebook_id = datadoggo_notebook.example.id
  cell_id     = "pub"
  title       = "OpenSearch free storage percent"
  columns     = jsonencode([{ name = "free_storage_percent", type = "int64" }])
  cells = jsonencode([
    { id = "src", type = "notebook_cells", attributes = { definition = { type = "analysis_sql", query = { data_source = "analysis_dataset", name = "report", query = { sql_query = "SELECT 1" } } } } },
    { id = "pub", type = "notebook_cells", attributes = { definition = { type = "analysis_transformation", query = { data_source = "analysis_dataset", name = "transformation_1", query = { source_dataset = "report", transformations = [] } } } } },
  ])
}
