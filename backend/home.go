package backend

type ProjectSummary struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Path         string `json:"path"`
	Star         bool   `json:"star"`
	LastModified string `json:"lastModified"`
	Status       string `json:"status"`
	ModelUsed    string `json:"modelUsed"`
	Port         int    `json:"port"`
	ExposedToLAN bool   `json:"exposedToLAN"`
	IsRunning    bool   `json:"isRunning"`
}

func (b *Backend) CopyToClipboard(text string) {
	b.app.Clipboard.SetText(text)
}
