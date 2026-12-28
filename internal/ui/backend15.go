package ui

import (
	"bytes"
	"fmt"
	"io"

	"github.com/ddvk/rmfakecloud/internal/app/hub"
	"github.com/ddvk/rmfakecloud/internal/storage"
	"github.com/ddvk/rmfakecloud/internal/storage/exporter"
	"github.com/ddvk/rmfakecloud/internal/ui/viewmodel"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

type backend15 struct {
	blobHandler blobHandler
	h           *hub.Hub
}

func (b *backend15) GetDocumentTree(uid string) (tree *viewmodel.DocumentTree, err error) {
	hashTree, err := b.blobHandler.GetCachedTree(uid)
	if err != nil {
		return nil, err
	}

	return viewmodel.DocTreeFromHashTree(hashTree), nil
}
func (b *backend15) Export(uid, docid, exporttype string, opt storage.ExportOption) (r io.ReadCloser, err error) {
	if exporttype == "rmdoc" {
		return b.blobHandler.ExportRmDoc(uid, docid)
	}
	if exporttype == "pdf" {
		rmdoc, exportErr := b.blobHandler.ExportRmDoc(uid, docid)
		if exportErr == nil {
			defer rmdoc.Close()
			r, err = exporter.RenderRmdoc(rmdoc)
			if err == nil {
				return r, nil
			}
			log.Warnf("rmdocs failed for sync15 document %s; using built-in renderer: %v", docid, err)
		} else {
			log.Warnf("could not export sync15 document %s for rmdocs: %v", docid, exportErr)
		}
	}
	r, err = b.blobHandler.Export(uid, docid)
	if err != nil || exporttype != "pdf" {
		return r, err
	}
	defer r.Close()
	pdf, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("built-in PDF renderer failed: %w", err)
	}
	if len(pdf) < 5 || !bytes.Equal(pdf[:5], []byte("%PDF-")) {
		return nil, fmt.Errorf("built-in renderer produced an empty or invalid PDF")
	}
	return io.NopCloser(bytes.NewReader(pdf)), nil
}

func (b *backend15) CreateDocument(uid, filename, parent string, stream io.Reader) (doc *storage.Document, err error) {
	doc, err = b.blobHandler.CreateBlobDocument(uid, filename, parent, stream)
	return
}

func (b *backend15) UpdateDocument(uid, docID, name, parent string) (err error) {
	return b.blobHandler.UpdateBlobDocument(uid, docID, name, parent)
}
func (b *backend15) CreateFolder(uid, name, parent string) (doc *storage.Document, err error) {
	return b.blobHandler.CreateBlobFolder(uid, name, parent)
}

func (b *backend15) DeleteDocument(uid, docID string) (err error) {
	return b.blobHandler.DeleteBlobDocument(uid, docID)
}

func (b *backend15) Sync(uid string) {
	b.h.NotifySync(uid, uuid.NewString())
}
