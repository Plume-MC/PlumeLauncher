package services_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"plumelauncher/internal/services"
)

func TestServiceExportAndPreviewImport(t *testing.T) {
	svc, id, _ := newContentServiceFixture(t)
	dest := filepath.Join(t.TempDir(), "instance.plume.zip")
	res, err := svc.ExportInstance(context.Background(), id, "plume", dest, false, nil)
	if err != nil {
		t.Fatalf("ExportInstance: %v", err)
	}
	if res.Path != dest || res.FileCount == 0 {
		t.Fatalf("result = %+v", res)
	}
	preview, err := svc.PreviewImport(context.Background(), dest)
	if err != nil {
		t.Fatalf("PreviewImport: %v", err)
	}
	if preview.Format != "plume" || preview.MCVersion != "1.21.4" || preview.FileCount == 0 {
		t.Fatalf("preview = %+v", preview)
	}
}

func TestServiceImportInstanceCreatesNewInstance(t *testing.T) {
	svc, id, _ := newContentServiceFixture(t)
	dest := filepath.Join(t.TempDir(), "instance.plume.zip")
	if _, err := svc.ExportInstance(context.Background(), id, "plume", dest, false, nil); err != nil {
		t.Fatal(err)
	}
	before, _ := svc.Instances.List()
	res, err := svc.ImportInstance(context.Background(), dest, "From Service", false, nil)
	if err != nil {
		t.Fatalf("ImportInstance: %v", err)
	}
	after, _ := svc.Instances.List()
	if len(after) != len(before)+1 || res.InstanceName != "From Service" {
		t.Fatalf("before=%d after=%d res=%+v", len(before), len(after), res)
	}
}

func TestServiceTransferMapsValidationAndCancel(t *testing.T) {
	svc, id, _ := newContentServiceFixture(t)
	if _, err := svc.ExportInstance(context.Background(), id, "rar", filepath.Join(t.TempDir(), "x"), false, nil); serviceCode(err) != services.ErrCodeValidation {
		t.Fatalf("bad format err = %v", err)
	}
	if _, err := svc.ExportInstance(context.Background(), id, "plume", "relative.zip", false, nil); serviceCode(err) != services.ErrCodeValidation {
		t.Fatalf("relative dest err = %v", err)
	}
	if _, err := svc.ExportInstance(context.Background(), "missing", "plume", filepath.Join(t.TempDir(), "x.zip"), false, nil); serviceCode(err) != services.ErrCodeNotFound {
		t.Fatalf("missing instance err = %v", err)
	}
	if _, err := svc.PreviewImport(context.Background(), ""); serviceCode(err) != services.ErrCodeValidation {
		t.Fatalf("empty source err = %v", err)
	}
	if _, err := svc.PreviewImport(context.Background(), filepath.Join(t.TempDir(), "missing.zip")); serviceCode(err) != services.ErrCodeNotFound {
		t.Fatalf("missing source err = %v", err)
	}
	bad := filepath.Join(t.TempDir(), "bad.zip")
	if err := os.WriteFile(bad, []byte("not a zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PreviewImport(context.Background(), bad); serviceCode(err) != services.ErrCodeValidation {
		t.Fatalf("corrupt archive err = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := svc.ImportInstance(ctx, bad, "", false, nil); serviceCode(err) != services.ErrCodeCancelled {
		t.Fatalf("cancelled import err = %v", err)
	}
}

func TestServiceUnsupportedLoaderIsIncompatible(t *testing.T) {
	svc, _, _ := newContentServiceFixture(t)
	pack := filepath.Join(t.TempDir(), "liteloader.mrpack")
	payload, err := contentExportForgeFixture()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pack, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PreviewImport(context.Background(), pack); serviceCode(err) != services.ErrCodeIncompatible {
		t.Fatalf("unsupported loader preview err = %v, want INCOMPATIBLE", err)
	}
}

func serviceCode(err error) services.ErrorCode {
	var se *services.ServiceError
	if errors.As(err, &se) {
		return se.Code
	}
	return ""
}

func contentExportForgeFixture() ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("modrinth.index.json")
	if err != nil {
		return nil, err
	}
	if _, err := w.Write([]byte(`{"formatVersion":1,"game":"minecraft","name":"Forge Pack","dependencies":{"minecraft":"1.20.1","liteloader":"1.12"},"files":[]}`)); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
