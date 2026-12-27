// Package files guarda arquivos numa pasta do servidor. Sem regra de negócio.
package files

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

var ErrNotFound = errors.New("arquivo não encontrado")

// Disk guarda arquivos numa pasta. O os.Root impede que um nome alcance algo fora dela.
type Disk struct{ root *os.Root }

// NewDisk abre a pasta (criando se preciso) e confere que dá para gravar nela, para o erro aparecer na partida.
func NewDisk(dir string) (*Disk, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("criar pasta de arquivos: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("abrir pasta de arquivos: %w", err)
	}
	d := &Disk{root: root}
	probe := ".teste-" + rand.Text()
	if err := errors.Join(d.Save(context.Background(), probe, nil), d.Delete(context.Background(), probe)); err != nil {
		return nil, errors.Join(err, root.Close())
	}
	return d, nil
}

func (d *Disk) Close() error { return d.root.Close() }

// Save grava num temporário e só então dá o nome final: quem lê nunca vê um arquivo pela metade.
func (d *Disk) Save(_ context.Context, name string, data []byte) error {
	tmp := ".tmp-" + rand.Text()
	f, err := d.root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return fmt.Errorf("criar arquivo: %w", err)
	}
	_, err = f.Write(data)
	if err = errors.Join(err, f.Sync(), f.Close()); err == nil {
		err = d.root.Rename(tmp, name)
	}
	if err != nil {
		return fmt.Errorf("gravar arquivo: %w", errors.Join(err, d.root.Remove(tmp)))
	}
	return nil
}

func (d *Disk) Open(_ context.Context, name string) (io.ReadSeekCloser, error) {
	f, err := d.root.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("abrir arquivo: %w", err)
	}
	return f, nil
}

// Delete de um arquivo que não existe não é erro.
func (d *Disk) Delete(_ context.Context, name string) error {
	if err := d.root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("apagar arquivo: %w", err)
	}
	return nil
}
