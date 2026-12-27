package catalog

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"strings"
	"testing"
)

type nopSeek struct{ *bytes.Reader }

func (nopSeek) Close() error { return nil }

type fakePhotos map[string][]byte

func (f fakePhotos) Save(_ context.Context, id string, b []byte) error { f[id] = b; return nil }
func (f fakePhotos) Delete(_ context.Context, id string) error         { delete(f, id); return nil }
func (f fakePhotos) Open(_ context.Context, id string) (io.ReadSeekCloser, error) {
	b, ok := f[id]
	if !ok {
		return nil, ErrPhotoNotFound
	}
	return nopSeek{bytes.NewReader(b)}, nil
}

func pngOf(t *testing.T, w, h int, c color.Color) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range w * h {
		img.Set(i%w, i/w, c)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestFotoDoModelo(t *testing.T) {
	ctx, f, photos := context.Background(), newFixture(t), fakePhotos{}
	red := pngOf(t, 8, 8, color.NRGBA{R: 200, A: 255})

	if _, err := f.svc.SetPhoto(ctx, emp, f.model.ID, red); !errors.Is(err, ErrPhotosUnavailable) {
		t.Fatalf("sem armazenamento = %v", err)
	}
	f.svc.WithPhotos(photos)
	if _, err := f.svc.Generate(ctx, GenerateInput{CompanyID: emp, ModelID: f.model.ID, Quantity: 1, ClientBatchID: b1}); err != nil {
		t.Fatal(err)
	}
	first, err := f.svc.SetPhoto(ctx, emp, f.model.ID, red)
	if err != nil || first.PhotoID == "" {
		t.Fatalf("a foto não entra na prova, então vale com o cadastro travado: %v", err)
	}
	second, err := f.svc.SetPhoto(ctx, emp, f.model.ID, red)
	if err != nil || second.PhotoID == first.PhotoID || len(photos) != 1 {
		t.Fatalf("trocar dá endereço novo e apaga a antiga: %v, guardadas %d", err, len(photos))
	}
	if _, err := f.svc.SetPhoto(ctx, "outra", f.model.ID, red); !errors.Is(err, ErrModelNotFound) || len(photos) != 1 {
		t.Errorf("outra empresa = %v, guardadas %d", err, len(photos))
	}
	if r, err := f.svc.Photo(ctx, strings.ToUpper(second.PhotoID)); err != nil {
		t.Errorf("abrir = %v", err)
	} else {
		_ = r.Close()
	}
	if _, err := f.svc.Photo(ctx, "../../etc/passwd"); !errors.Is(err, ErrPhotoNotFound) {
		t.Errorf("id que não é UUID = %v", err)
	}
	if m, err := f.svc.RemovePhoto(ctx, emp, f.model.ID); err != nil || m.PhotoID != "" || len(photos) != 0 {
		t.Errorf("remover = %v, guardadas %d", err, len(photos))
	}
}

func TestCleanPhoto(t *testing.T) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4)), nil); err != nil {
		t.Fatal(err)
	}
	// Um bloco APP1 (onde o celular grava o local) logo depois do início do JPEG.
	secret := "GPS-LOCAL-DA-CASA"
	withExif := append([]byte{0xFF, 0xD8, 0xFF, 0xE1, 0, byte(len(secret) + 2)}, secret...)
	withExif = append(withExif, buf.Bytes()[2:]...)
	out, err := cleanPhoto(withExif)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out, []byte(secret)) {
		t.Error("os dados escondidos passaram")
	}

	out, err = cleanPhoto(pngOf(t, 8, 8, color.Transparent))
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if r, _, _, _ := img.At(3, 3).RGBA(); r < 0xF000 {
		t.Errorf("transparente deveria virar branco: %x", r)
	}

	for name, raw := range map[string][]byte{
		"vazio": nil, "HTML": []byte("<html><script>"), "cortada": buf.Bytes()[:buf.Len()/2], "grande demais": pngOf(t, maxPhotoSide+1, 1, color.White),
	} {
		if _, err := cleanPhoto(raw); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s = %v, quero ErrInvalid", name, err)
		}
	}
}

// lostReply confirma a transação e perde a resposta, como uma conexão que cai no commit.
type lostReply struct{}

func (lostReply) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return errors.Join(fn(ctx), errors.New("conexão caiu"))
}

func TestFotoNaoEApagadaSeOBancoJaAUsa(t *testing.T) {
	ctx, f, photos := context.Background(), newFixture(t), fakePhotos{}
	f.svc.WithPhotos(photos)
	f.svc.tx = lostReply{}
	if _, err := f.svc.SetPhoto(ctx, emp, f.model.ID, pngOf(t, 4, 4, color.White)); err == nil {
		t.Fatal("quero o erro da conexão")
	}
	m, err := f.svc.Model(ctx, emp, f.model.ID)
	if err != nil || m.PhotoID == "" || photos[m.PhotoID] == nil {
		t.Errorf("o banco aponta para %q e o arquivo sumiu (%v)", m.PhotoID, err)
	}
}
