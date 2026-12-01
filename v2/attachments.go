package v2

import (
	"time"

	"github.com/pikselisbusiness/common-plugin/common"
)

// Attachments are files a plugin keeps in the host's storage. Field names follow
// the external API /attachments.
//
// The host files a plugin's attachments under the plugin's own namespace: a
// plugin reads and deletes only attachments it created, never those of the ERP
// or of other plugins.

// AttachmentCreateRequest creates an attachment. Field names follow the
// external API POST /attachments.
type AttachmentCreateRequest struct {
	// ParentId groups the plugin's attachments (one storage folder per id).
	ParentId uint `json:"parentId"`
	// ParentType is not used: plugin attachments cannot be attached to ERP records.
	ParentType string         `json:"parentType,omitempty"`
	Filename   string         `json:"filename"`
	MimeType   string         `json:"mimeType,omitempty"`
	Content    []byte         `json:"content,omitempty"`
	Options    map[string]any `json:"options,omitempty"`
	IsPublic   bool           `json:"isPublic"`
	// Type is "file" (default) or "url".
	Type        string `json:"type,omitempty"`
	ExternalUrl string `json:"externalUrl,omitempty"`
}

type AttachmentCreateResponse struct {
	AttachmentId uint   `json:"attachmentId"`
	Url          string `json:"url"`
	Type         string `json:"type"`
}

// AttachmentDownload is an attachment with its content, like the external API
// GET /attachments/:attachmentId/download. Content is empty for type "url".
type AttachmentDownload struct {
	AttachmentId uint      `json:"attachmentId"`
	Filename     string    `json:"filename"`
	MimeType     string    `json:"mimeType"`
	Content      []byte    `json:"content,omitempty"`
	Size         int64     `json:"size"`
	CreatedAt    time.Time `json:"createdAt"`
	IsPublic     bool      `json:"isPublic"`
	Type         string    `json:"type"`
	ExternalUrl  string    `json:"externalUrl,omitempty"`
}

// FileUploadRequest is the request in the host's upload call.
func (r AttachmentCreateRequest) FileUploadRequest() common.FileUploadRequest {
	return common.FileUploadRequest{
		ParentId:    r.ParentId,
		ParentType:  r.ParentType,
		FileName:    r.Filename,
		MimeType:    r.MimeType,
		Content:     r.Content,
		IsPublic:    r.IsPublic,
		Options:     r.Options,
		Type:        r.Type,
		ExternalUrl: r.ExternalUrl,
	}
}

// AttachmentCreateResponseFrom maps the host's upload response.
func AttachmentCreateResponseFrom(r common.FileUploadResponse) AttachmentCreateResponse {
	return AttachmentCreateResponse{AttachmentId: r.UploadId, Url: r.PreviewPath, Type: r.Type}
}

// AttachmentDownloadFrom maps the host's file read.
func AttachmentDownloadFrom(f common.FileDownloadResponse) AttachmentDownload {
	return AttachmentDownload{
		AttachmentId: f.UploadId,
		Filename:     f.FileName,
		MimeType:     f.MimeType,
		Content:      f.Content,
		Size:         f.Size,
		CreatedAt:    f.CreatedAt,
		IsPublic:     f.IsPublic,
		Type:         f.Type,
		ExternalUrl:  f.ExternalUrl,
	}
}
