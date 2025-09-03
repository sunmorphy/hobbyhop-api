package models

// ImageKit integration models
type ImageUploadRequest struct {
	File     []byte `json:"file"`
	FileName string `json:"fileName"`
	Folder   string `json:"folder,omitempty"`
}

type ImageUploadResponse struct {
	FileID   string `json:"fileId"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	FilePath string `json:"filePath"`
	Size     int64  `json:"size"`
	FileType string `json:"fileType"`
	Height   int    `json:"height"`
	Width    int    `json:"width"`
}

type ImageKitConfig struct {
	PublicKey    string
	PrivateKey   string
	URLEndpoint  string
	UploadFolder string
}