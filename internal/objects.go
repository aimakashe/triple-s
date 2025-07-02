package internal

type Object struct {
	Name     string `json:"name"`
	Bucket   string `json:"bucket"`
	FilePath string `json:"filepath"`
}
