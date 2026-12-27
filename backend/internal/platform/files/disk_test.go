package files

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestDisk(t *testing.T) {
	ctx, dir := context.Background(), filepath.Join(t.TempDir(), "fotos")
	d, err := NewDisk(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Save(ctx, "a", []byte("oi")); err != nil {
		t.Fatal(err)
	}
	f, err := d.Open(ctx, "a")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(f)
	_ = f.Close()
	if string(got) != "oi" {
		t.Errorf("lido = %q", got)
	}
	if left, _ := os.ReadDir(dir); len(left) != 1 {
		t.Errorf("sobrou temporário: %v", left)
	}
	for range 2 {
		if err := d.Delete(ctx, "a"); err != nil {
			t.Errorf("apagar: %v", err)
		}
	}
	if _, err := d.Open(ctx, "a"); !errors.Is(err, ErrNotFound) {
		t.Errorf("apagado = %v", err)
	}
	if err := d.Save(ctx, "../fora", nil); err == nil {
		t.Error("gravou fora da pasta")
	}
	if _, err := NewDisk(filepath.Join("/proc", "nao-grava")); err == nil {
		t.Error("pasta sem escrita deveria falhar na partida")
	}
}
