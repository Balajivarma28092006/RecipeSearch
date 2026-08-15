package recipies

type Recipie struct {
	Name        string        `json:"name"`
	Ingredients []Ingredients `json:"ingredients"`
}

type Ingredients struct {
	Name     string `json:"name"`
	Quantity string `json:"Quantity"`
}
