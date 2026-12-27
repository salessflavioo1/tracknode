package catalog

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // registra o PNG no image.Decode
	"io"

	"github.com/google/uuid"
)

const (
	maxPhotoBody = 1 << 20 // o painel reduz a imagem antes de enviar
	maxPhotoSide = 2400    // limita a memória gasta para abrir a imagem
)

// Photos é a porta do armazenamento das fotos. Cada foto tem um id novo, então o conteúdo de um id nunca muda.
type Photos interface {
	Save(ctx context.Context, id string, jpeg []byte) error
	Open(ctx context.Context, id string) (io.ReadSeekCloser, error) // ErrPhotoNotFound
	Delete(ctx context.Context, id string) error
}

// WithPhotos liga o armazenamento. Sem ele, trocar foto devolve ErrPhotosUnavailable e o resto funciona.
func (s *Service) WithPhotos(p Photos) { s.photos, s.photoSlot = p, make(chan struct{}, 1) }

// SetPhoto troca a foto do modelo. Vale mesmo com itens gerados: a foto não entra na prova.
func (s *Service) SetPhoto(ctx context.Context, companyID, modelID string, raw []byte) (Model, error) {
	if s.photos == nil {
		return Model{}, ErrPhotosUnavailable
	}
	if _, err := s.Model(ctx, companyID, modelID); err != nil { // antes de gastar memória com a imagem
		return Model{}, err
	}
	select {
	case s.photoSlot <- struct{}{}:
	case <-ctx.Done():
		return Model{}, fmt.Errorf("esperar a vez da foto: %w", ctx.Err())
	}
	clean, err := cleanPhoto(raw)
	<-s.photoSlot
	if err != nil {
		return Model{}, err
	}
	id := uuid.NewString()
	if err := s.photos.Save(ctx, id, clean); err != nil {
		return Model{}, fmt.Errorf("guardar foto: %w", err)
	}
	m, err := s.replacePhoto(ctx, companyID, modelID, id)
	if err != nil {
		// O banco pode ter confirmado e só a resposta se perdido: apaga o arquivo novo apenas com a certeza de que não é usado.
		ctx := context.WithoutCancel(ctx)
		if m, readErr := s.Model(ctx, companyID, modelID); readErr == nil && m.PhotoID != id {
			err = errors.Join(err, s.photos.Delete(ctx, id))
		}
		return Model{}, err
	}
	return m, nil
}

func (s *Service) RemovePhoto(ctx context.Context, companyID, modelID string) (Model, error) {
	if s.photos == nil {
		return Model{}, ErrPhotosUnavailable
	}
	return s.replacePhoto(ctx, companyID, modelID, "")
}

func (s *Service) replacePhoto(ctx context.Context, companyID, modelID, id string) (Model, error) {
	var (
		out Model
		old string
	)
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		m, err := s.repo.FindModelForUpdate(ctx, companyID, modelID)
		if err != nil {
			return fmt.Errorf("buscar modelo: %w", err)
		}
		old, m.PhotoID, m.UpdatedAt = m.PhotoID, id, s.now()
		if err := s.repo.SetModelPhoto(ctx, m); err != nil {
			return fmt.Errorf("trocar foto: %w", err)
		}
		out = m
		return nil
	})
	if err != nil {
		return Model{}, err
	}
	if old != "" {
		// Já trocada no banco. Se o arquivo antigo não sair, sobra um arquivo sem dono, e a troca continua valendo.
		_ = s.photos.Delete(context.WithoutCancel(ctx), old)
	}
	return out, nil
}

// Photo abre a foto para leitura. É pública: aparece na página do QR.
func (s *Service) Photo(ctx context.Context, id string) (io.ReadSeekCloser, error) {
	u, err := uuid.Parse(id)
	if err != nil || s.photos == nil {
		return nil, ErrPhotoNotFound
	}
	f, err := s.photos.Open(ctx, u.String())
	if err != nil {
		return nil, fmt.Errorf("abrir foto: %w", err)
	}
	return f, nil
}

// cleanPhoto confere que é mesmo uma imagem e a regrava em JPEG: só os pixels passam, então saem os dados escondidos
// (local, aparelho) e qualquer conteúdo pendurado no arquivo. Fundo transparente vira branco.
func cleanPhoto(raw []byte) ([]byte, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || (format != "jpeg" && format != "png") {
		return nil, fmt.Errorf("%w: a foto deve ser JPG ou PNG", ErrInvalid)
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxPhotoSide || cfg.Height > maxPhotoSide {
		return nil, fmt.Errorf("%w: a foto deve ter no máximo %d pixels de lado", ErrInvalid, maxPhotoSide)
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%w: não foi possível ler a foto", ErrInvalid)
	}
	dst := image.NewRGBA(image.Rect(0, 0, cfg.Width, cfg.Height))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Over)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 85}); err != nil {
		return nil, fmt.Errorf("regravar foto: %w", err)
	}
	return buf.Bytes(), nil
}
