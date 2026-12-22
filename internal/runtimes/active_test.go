package runtimes

import (
	"context"
	"testing"
)

func TestJavaDownloaderIsAnyDownloadingAndCancelAll(t *testing.T) {
	d := NewJavaDownloader(t.TempDir())
	if d.IsAnyDownloading() {
		t.Fatal("fresh downloader must report no active downloads")
	}
	ctx, cancel := context.WithCancel(context.Background())
	op := &downloadOp{ctx: ctx, cancel: cancel, major: 21}
	d.mu.Lock()
	d.active[21] = op
	d.mu.Unlock()
	if !d.IsAnyDownloading() {
		t.Fatal("inserted op must count as active downloading")
	}
	d.CancelAll()
	if op.ctx.Err() == nil {
		t.Fatal("CancelAll must cancel the download context")
	}
}
