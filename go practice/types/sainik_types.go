package types

type Sainik struct {
	Name string `json:"name"`
	Coy  string `json:"coy"`
	Duty *Duty  `json:"duty"`
}
