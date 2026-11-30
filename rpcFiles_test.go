package shared

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

type fileProbe struct {
	API
	fail bool
}

func (s *fileProbe) GetFile(context RequestContext, uploadId uint) (FileDownloadResponse, error) {
	if s.fail {
		return FileDownloadResponse{}, errors.New("not this plugin's upload")
	}
	if context.OrganizationId != 7 || uploadId != 9 {
		return FileDownloadResponse{}, errors.New("incorrect RPC arguments")
	}
	return FileDownloadResponse{
		UploadId: 9, FileName: "a.png", MimeType: "image/png", Size: 3, Type: "file",
		CreatedAt: time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC), Content: []byte{1, 2, 3},
	}, nil
}

func TestGetFileRPC(t *testing.T) {
	probe := &fileProbe{}
	client := featureReadClient(t, probe)
	for name, get := range map[string]func() (FileDownloadResponse, error){
		"v1": func() (FileDownloadResponse, error) { return client.GetFile(RequestContext{OrganizationId: 7}, 9) },
		"v2": func() (FileDownloadResponse, error) {
			return client.V2().Attachments().GetAttachment(RequestContext{OrganizationId: 7}, 9)
		},
	} {
		file, err := get()
		if err != nil || file.FileName != "a.png" || !bytes.Equal(file.Content, []byte{1, 2, 3}) || file.CreatedAt.Year() != 2026 {
			t.Fatalf("%s roundtrip: %+v %v", name, file, err)
		}
	}
	probe.fail = true
	if _, err := client.GetFile(RequestContext{OrganizationId: 7}, 9); err == nil || err.Error() != "not this plugin's upload" {
		t.Fatalf("error lost: %v", err)
	}
}
