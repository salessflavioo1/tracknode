package auth

import "fmt"

// codeMail monta a mensagem. Os textos são fixos e o código são 6 números: nada de fora entra no HTML.
func codeMail(p CodePurpose, to, code string, usable, exists bool) Mail {
	m := Mail{To: to}
	switch {
	case usable && p == PurposeSignup:
		m.Subject = "Seu código do TrackNode"
		return withCodeBody(m, "Seu código para confirmar o e-mail:", code)
	case usable:
		m.Subject = "Código para trocar a senha do TrackNode"
		return withCodeBody(m, "Seu código para criar uma senha nova:", code)
	case p == PurposeSignup:
		m.Subject = "Você já tem conta no TrackNode"
		return withNotice(m, "Alguém pediu para criar uma conta com este e-mail, mas ela já existe. Para usá-la, toque em Entrar no app. Se esqueceu a senha, toque em \"Esqueci a senha\".")
	case exists:
		m.Subject = "Senha da sua conta no TrackNode"
		return withNotice(m, "Esta conta é da equipe de uma empresa. Quem troca a senha dela é o administrador da empresa.")
	}
	m.Subject = "Não há conta com este e-mail no TrackNode"
	return withNotice(m, "Alguém pediu para trocar a senha de uma conta com este e-mail, mas ela não existe. Para criar uma, toque em Criar conta no app.")
}

const ignore = "Não foi você? Ignore esta mensagem: nada muda."

func withCodeBody(m Mail, title, code string) Mail {
	const how = "Ele vale por 15 minutos. Digite no app e não o passe para ninguém."
	m.Text = fmt.Sprintf("TrackNode\n\n%s\n\n%s\n\n%s\n\n%s\n", title, code, how, ignore)
	m.HTML = layout(`<p>` + title + `</p><p style="font:700 40px monospace;letter-spacing:6px;margin:16px 0">` + code + `</p><p>` + how + `</p>`)
	return m
}

func withNotice(m Mail, text string) Mail {
	m.Text = fmt.Sprintf("TrackNode\n\n%s\n\n%s\n", text, ignore)
	m.HTML = layout(`<p>` + text + `</p>`)
	return m
}

func layout(body string) string {
	return `<!doctype html><html lang="pt-BR"><body style="margin:0;padding:32px;font:16px/24px Arial,sans-serif;color:#0F172A;background:#FFFFFF">` +
		`<p style="font-size:22px;font-weight:700;margin:0 0 16px">Track<span style="color:#1F5BFF">Node</span></p>` + body +
		`<p style="font-size:14px;color:#475569">` + ignore + `</p></body></html>`
}
