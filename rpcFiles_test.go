package shared

import (
	"bytes"
	"errors"
	"testing"
	"time"

	v2 "github.com/pikselisbusiness/common-plugin/v2"
)

type fileProbe struct {
	API
	fail     bool
	uploaded FileUploadRequest
}

func (s *fileProbe) GetFile(context RequestContext, uploadId uint) (FileDownloadResponse, error) {
	if s.fail {
		return FileDownloadResponse{}, errors.New("upload not found")
	}
	if context.OrganizationId != 7 || uploadId != 9 {
		return FileDownloadResponse{}, errors.New("incorrect RPC arguments")
	}
	return FileDownloadResponse{
		UploadId: 9, FileName: "a.png", MimeType: "image/png", Size: 3, IsPublic: true, Type: "file",
		CreatedAt: time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC), Content: []byte{1, 2, 3},
	}, nil
}

func (s *fileProbe) UploadFile(context RequestContext, request FileUploadRequest) (FileUploadResponse, error) {
	s.uploaded = request
	return FileUploadResponse{UploadId: 11, PreviewPath: "/uploads/common/x/b.pdf", Type: "file"}, nil
}

func TestGetFileRPC(t *testing.T) {
	probe := &fileProbe{}
	client := featureReadClient(t, probe)
	ctx := RequestContext{OrganizationId: 7}

	file, err := client.GetFile(ctx, 9)
	if err != nil || file.FileName != "a.png" || !bytes.Equal(file.Content, []byte{1, 2, 3}) || file.CreatedAt.Year() != 2026 || !file.IsPublic {
		t.Fatalf("v1 roundtrip: %+v %v", file, err)
	}

	// v2 uses the external API names.
	attachment, err := client.V2().Attachments().GetAttachment(ctx, 9)
	want := v2.AttachmentDownload{AttachmentId: 9, Filename: "a.png", MimeType: "image/png", Size: 3, IsPublic: true, Type: "file",
		CreatedAt: time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC), Content: []byte{1, 2, 3}}
	if err != nil || attachment.AttachmentId != want.AttachmentId || attachment.Filename != want.Filename || attachment.MimeType != want.MimeType ||
		attachment.Size != want.Size || !attachment.IsPublic || attachment.Type != "file" || !attachment.CreatedAt.Equal(want.CreatedAt) ||
		!bytes.Equal(attachment.Content, want.Content) {
		t.Fatalf("v2 roundtrip: %+v %v", attachment, err)
	}

	created, err := client.V2().Attachments().CreateAttachment(ctx, v2.AttachmentCreateRequest{ParentId: 3, Filename: "b.pdf", MimeType: "application/pdf", Content: []byte{4}, IsPublic: true})
	if err != nil || created != (v2.AttachmentCreateResponse{AttachmentId: 11, Url: "/uploads/common/x/b.pdf", Type: "file"}) {
		t.Fatalf("v2 create: %+v %v", created, err)
	}
	if probe.uploaded.FileName != "b.pdf" || probe.uploaded.ParentId != 3 || !probe.uploaded.IsPublic || probe.uploaded.MimeType != "application/pdf" {
		t.Fatalf("v2 create request: %+v", probe.uploaded)
	}

	probe.fail = true
	if _, err := client.V2().Attachments().GetAttachment(ctx, 9); err == nil || err.Error() != "upload not found" {
		t.Fatalf("error lost: %v", err)
	}
}
