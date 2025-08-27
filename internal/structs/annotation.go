package structs

type Annotation struct {
	ContractID       string `json:"contract_id"`
	OpenContractID   string `json:"open_contract_id"`
	ID               int    `json:"id"`
	AnnotationID     int    `json:"annotation_id"`
	Quote            string `json:"quote"`
	Text             string `json:"string"`
	Category         string `json:"category"`
	CategoryKey      string `json:"category_key"`
	ArticleReference string `json:"article_reference"`
	PageNo           int    `json:"page_no"`
	Ranges           string `json:"ranges"`
	Cluster          string `json:"cluster"`
}

type AnnotationResponse struct {
	Total  int32
	Result []Annotation
}

type ResultItem struct {
	Index  string                 `json:"_index"`
	Type   string                 `json:"_type"`
	Score  float32                `json:"_score"`
	Source map[string]interface{} `json:"_source"`
}

type Term map[string]interface{}

type Result struct {
	Hits struct {
		Total int `json:"total"`
	} `json:"hits"`
}

type ResultWithHits struct {
	Hits struct {
		Total int          `json:"total"`
		Hits  []ResultItem `json:"hits"`
	} `json:"hits"`
}

type Shape struct {
	Type     string `json:"type"`
	Geometry struct {
		X      float64 `json:"x"`
		Y      float64 `json:"y"`
		Width  float64 `json:"width"`
		Height float64 `json:"height"`
	} `json:"geometry"`
}

type Range map[string]interface{}

type Page struct {
	ID               int    `json:"id"`
	PageNo           int    `json:"page_no"`
	Quote            string `json:"quote"`
	ArticleReference string `json:"article_reference"`
	Shapes           []Shape
	Ranges           []Range
}

type AnnotationGroup struct {
	ID             string `json:"id"`
	ContractID     string `json:"contract_id"`
	OpenContractID string `json:"open_contracting_id"`
	Text           string `json:"text"`
	CategoryKey    string `json:"category_key"`
	Category       string `json:"category"`
	Pages          []Page `json:"pages"`
	Cluster        string `json:"cluster"`
}
