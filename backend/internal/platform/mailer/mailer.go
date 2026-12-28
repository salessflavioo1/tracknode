// Package mailer envia e-mail por SMTP, em segundo plano. Sem regra de negócio: o texto vem de quem chama.
package mailer

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

type Message struct {
	To, Subject, Text, HTML string
}

type Config struct {
	Host     string
	Port     int // 465 = TLS desde o início; as outras exigem STARTTLS
	Username string
	Password string
	From     string // endereço, com ou sem nome de exibição
}

// SMTP fala com o servidor de saída. A senha só viaja cifrada; sem TLS, só na própria máquina (teste local).
type SMTP struct {
	cfg  Config
	from *mail.Address
}

func NewSMTP(cfg Config) (*SMTP, error) {
	from, err := mail.ParseAddress(cfg.From)
	if err != nil {
		return nil, fmt.Errorf("remetente inválido: %w", err)
	}
	return &SMTP{cfg: cfg, from: from}, nil
}

func (s *SMTP) Send(ctx context.Context, m Message) error {
	raw, err := s.build(m, time.Now().UTC())
	if err != nil {
		return err
	}
	addr := net.JoinHostPort(s.cfg.Host, strconv.Itoa(s.cfg.Port))
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("conectar ao servidor de e-mail: %w", err)
	}
	defer func() { _ = conn.Close() }()
	if deadline, ok := ctx.Deadline(); ok { // o net/smtp não conhece o ctx: o prazo vai na conexão
		if err := conn.SetDeadline(deadline); err != nil {
			return fmt.Errorf("definir prazo do envio: %w", err)
		}
	}
	tlsCfg := &tls.Config{ServerName: s.cfg.Host, MinVersion: tls.VersionTLS12}
	implicit := s.cfg.Port == 465
	if implicit {
		conn = tls.Client(conn, tlsCfg)
	}
	c, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		return fmt.Errorf("iniciar SMTP: %w", err)
	}
	defer func() { _ = c.Close() }()
	if !implicit {
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(tlsCfg); err != nil {
				return fmt.Errorf("cifrar a conexão: %w", err)
			}
		} else if !loopback(s.cfg.Host) {
			return errors.New("o servidor de e-mail não oferece conexão cifrada")
		}
	}
	if s.cfg.Username != "" {
		if err := c.Auth(smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)); err != nil {
			return fmt.Errorf("autenticar no servidor de e-mail: %w", err)
		}
	}
	if err := c.Mail(s.from.Address); err != nil {
		return fmt.Errorf("informar remetente: %w", err)
	}
	if err := c.Rcpt(m.To); err != nil {
		return errors.New("destinatário recusado pelo servidor de e-mail") // o texto do servidor repete o endereço
	}
	w, err := c.Data()
	if err != nil {
		return refused("iniciar mensagem", err)
	}
	if _, err := w.Write(raw); err != nil {
		return refused("enviar mensagem", err)
	}
	if err := w.Close(); err != nil {
		return refused("concluir mensagem", err)
	}
	_ = c.Quit() // já aceita: falha ao se despedir não muda o resultado
	return nil
}

// refused guarda só o código da recusa: depois do destinatário, o texto do servidor pode repetir o endereço.
func refused(step string, err error) error {
	var te *textproto.Error
	if errors.As(err, &te) {
		return fmt.Errorf("%s: recusada pelo servidor de e-mail (código %d)", step, te.Code)
	}
	return fmt.Errorf("%s: %w", step, err)
}

func loopback(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}

func (s *SMTP) build(m Message, at time.Time) ([]byte, error) {
	if strings.ContainsAny(m.To, "\r\n") {
		return nil, errors.New("destinatário inválido")
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for _, part := range []struct{ kind, text string }{{"text/plain", m.Text}, {"text/html", m.HTML}} {
		w, err := mw.CreatePart(textproto.MIMEHeader{"Content-Type": {part.kind + "; charset=utf-8"}, "Content-Transfer-Encoding": {"quoted-printable"}})
		if err != nil {
			return nil, fmt.Errorf("montar mensagem: %w", err)
		}
		q := quotedprintable.NewWriter(w)
		if _, err := q.Write([]byte(part.text)); err != nil {
			return nil, fmt.Errorf("montar mensagem: %w", err)
		}
		if err := q.Close(); err != nil {
			return nil, fmt.Errorf("montar mensagem: %w", err)
		}
	}
	if err := mw.Close(); err != nil {
		return nil, fmt.Errorf("montar mensagem: %w", err)
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, "From: %s\r\nTo: <%s>\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\nAuto-Submitted: auto-generated\r\nContent-Type: multipart/alternative; boundary=%s\r\n\r\n",
		s.from.String(), m.To, mime.QEncoding.Encode("utf-8", m.Subject), at.Format(time.RFC1123Z), mw.Boundary())
	out.Write(body.Bytes())
	return out.Bytes(), nil
}

type Sender interface {
	Send(ctx context.Context, m Message) error
}

const (
	queueSize   = 100
	sendTimeout = 20 * time.Second
)

var ErrFull = errors.New("fila de e-mail cheia")

// Queue entrega em segundo plano: servidor de e-mail lento não segura quem pediu, e o tempo da resposta não revela se
// houve envio. Uma mensagem que falha é registrada no log, sem o endereço; a pessoa pede outra.
type Queue struct {
	sender Sender
	log    *slog.Logger
	ch     chan Message
}

func NewQueue(s Sender, log *slog.Logger) *Queue {
	return &Queue{sender: s, log: log, ch: make(chan Message, queueSize)}
}

func (q *Queue) Enqueue(m Message) error {
	select {
	case q.ch <- m:
		return nil
	default:
		q.log.Error("fila de e-mail cheia: mensagem recusada")
		return ErrFull
	}
}

// Run envia até o ctx terminar.
func (q *Queue) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case m := <-q.ch:
			sendCtx, cancel := context.WithTimeout(ctx, sendTimeout)
			if err := q.sender.Send(sendCtx, m); err != nil {
				q.log.Error("e-mail não enviado", "erro", err)
			}
			cancel()
		}
	}
}
