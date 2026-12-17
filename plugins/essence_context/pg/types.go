package pg

type PageObject struct {
	PageId string           `json:"ck_page"`
	Action string           `json:"cn_action"`
	Name   string           `json:"cv_name"`
	Url    string           `json:"cv_url"`
	Json   PageObjectResult `json:"json"`
}

type PageObjectResult struct {
	Children    []map[string]any `json:"children"`
	GlobalValue map[string]any   `json:"global_value"`
	Route       map[string]any   `json:"route"`
}
