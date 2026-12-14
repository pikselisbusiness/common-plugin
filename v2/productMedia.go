package v2

// ProductMediaUploadRequest is the body of AddProductMedia.
type ProductMediaUploadRequest struct {
	Items []ProductMediaUpload `json:"mediaItems"`
}

// ProductMediaDeleteRequest names the media files DeleteProductMedia removes.
type ProductMediaDeleteRequest struct {
	MediaFileIds []uint `json:"mediaFileIds"`
}

// ProductMediaReorderRequest is the body of ReorderProductMedia.
type ProductMediaReorderRequest struct {
	Items []ProductMediaOrder `json:"mediaItems"`
}

// ProductMediaUpload is one file for AddProductMedia. The external API sends
// the content base64-encoded; over the plugin API it is the raw bytes.
type ProductMediaUpload struct {
	Filename string `json:"filename"`
	Content  []byte `json:"content"`
	// ContentType is detected from the content when empty.
	ContentType string `json:"contentType"`
}

// ProductMediaUploadResult is the outcome of one ProductMediaUpload.
type ProductMediaUploadResult struct {
	MediaFileId uint   `json:"mediaFileId"`
	Filename    string `json:"filename"`
	Success     bool   `json:"success"`
	Error       string `json:"error,omitempty"`
}

// ProductMediaOrder sets the display position of one product media file.
type ProductMediaOrder struct {
	MediaFileId uint `json:"mediaFileId"`
	SortOrder   int  `json:"sortOrder"`
}
