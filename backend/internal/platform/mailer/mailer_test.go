package mailer

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/mail"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

// fakeServer é um SMTP mínimo, sem TLS, que devolve a mensagem recebida.
func fakeServer(t *testing.T) (int, <-chan string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	got := make(chan string, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer func() { _ = c.Close() }()
		r := bufio.NewReader(c)
		say := func(s string) { _, _ = io.WriteString(c, s+"\r\n") }
		say("220 teste")
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			switch cmd := strings.ToUpper(strings.TrimSpace(line)); {
			case strings.HasPrefix(cmd, "EHLO"):
				say("250 teste")
			case cmd == "DATA":
				say("354 pode mandar")
				var b strings.Builder
				for {
					l, err := r.ReadString('\n')
					if err != nil || l == ".\r\n" {
						break
					}
					b.WriteString(l)
				}
				got <- b.String()
				say("250 ok")
			case cmd == "QUIT":
				say("221 tchau")
				return
			default:
				say("250 ok")
			}
		}
	}()
	return l.Addr().(*net.TCPAddr).Port, got
}

func TestEnvio(t *testing.T) {
	port, got := fakeServer(t)
	s, err := NewSMTP(Config{Host: "127.0.0.1", Port: port, From: "TrackNode <nao-responda@exemplo.example>"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.Send(ctx, Message{To: "ana@exemplo.example", Subject: "Seu código", Text: "é 482913", HTML: "<p>é 482913</p>"}); err != nil {
		t.Fatal(err)
	}
	m, err := mail.ReadMessage(strings.NewReader(<-got))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(m.Body)
	if m.Header.Get("To") != "<ana@exemplo.example>" || !strings.HasPrefix(m.Header.Get("Subject"), "=?utf-8?") || strings.Count(string(body), "482913") != 2 {
		t.Errorf("mensagem = %v\n%s", m.Header, body)
	}
}

func TestRecusas(t *testing.T) {
	// O texto do servidor pode repetir o endereço, que não vai para o log.
	if err := refused("concluir mensagem", &textproto.Error{Code: 554, Msg: "ana@exemplo.example is not verified"}); strings.Contains(err.Error(), "ana") || !strings.Contains(err.Error(), "554") {
		t.Errorf("recusa = %v", err)
	}
	if _, err := NewSMTP(Config{From: "sem arroba"}); err == nil {
		t.Error("remetente inválido deveria falhar na partida")
	}
	s, _ := NewSMTP(Config{Host: "127.0.0.1", Port: 1, From: "a@b.example"})
	if err := s.Send(context.Background(), Message{To: "a@b.example\r\nBcc: x@y.example"}); err == nil {
		t.Error("quebra de linha no destinatário injetaria cabeçalho")
	}
	if loopback("smtp.exemplo.example") || !loopback("127.0.0.1") {
		t.Error("só a própria máquina dispensa TLS")
	}
}

type stuck struct{ release chan struct{} }

func (s stuck) Send(context.Context, Message) error { <-s.release; return errors.New("falhou") }

func TestFilaNaoSeguraQuemPede(t *testing.T) {
	s := stuck{make(chan struct{})}
	q := NewQueue(s, slog.New(slog.DiscardHandler))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { q.Run(ctx); close(done) }()
	full := false
	for range queueSize + 2 {
		full = full || errors.Is(q.Enqueue(Message{}), ErrFull)
	}
	if !full {
		t.Error("com o servidor parado, a fila deveria encher e recusar")
	}
	cancel()
	close(s.release)
	<-done
}
