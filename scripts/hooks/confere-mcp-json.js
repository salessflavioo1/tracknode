// Confere um .mcp.json versionado (ADR 0015): lê o JSON da entrada padrão e sai com 1, listando os
// problemas, se algum servidor tiver segredo ou endereço literal. Regras:
// - servidor http: url "https://" com nome de host (nunca IP) ou só "${VARIAVEL}";
// - todo valor de headers e de env é só "${VARIAVEL}" (com "Bearer " antes, se for o caso).
// Usado pelo pre-commit, pelo protocolo de sessão e pelo testa-hooks.
const variavel = /^(Bearer )?\$\{[A-Z][A-Z0-9_]*\}$/;
const ip = /^(\d{1,3}(\.\d{1,3}){3}|\[[0-9a-fA-F:]+\])(:\d+)?$/;
const problemas = [];
let cfg;
try {
  cfg = JSON.parse(require("fs").readFileSync(0, "utf8"));
} catch (e) {
  console.log(".mcp.json invalido (JSON nao parseia).");
  process.exit(1);
}
const servidores = cfg && cfg.mcpServers;
if (!servidores || typeof servidores !== "object") problemas.push("falta o objeto mcpServers.");
for (const [nome, s] of Object.entries(servidores || {})) {
  if (s.url !== undefined && !/^\$\{[A-Z][A-Z0-9_]*\}$/.test(s.url)) {
    let u;
    try { u = new URL(s.url); } catch { problemas.push(`${nome}: url invalida.`); continue; }
    if (u.protocol !== "https:") problemas.push(`${nome}: url sem https.`);
    if (ip.test(u.host)) problemas.push(`${nome}: url com IP literal; use \${VARIAVEL}.`);
    if (u.username || u.password || u.search) problemas.push(`${nome}: url com credencial ou parametros; use headers com \${VARIAVEL}.`);
  }
  for (const campo of ["headers", "env"]) {
    for (const [chave, valor] of Object.entries(s[campo] || {})) {
      if (!variavel.test(String(valor))) problemas.push(`${nome}: ${campo}.${chave} tem valor literal; use \${VARIAVEL}.`);
    }
  }
}
if (problemas.length) {
  console.log(problemas.join("\n"));
  process.exit(1);
}
