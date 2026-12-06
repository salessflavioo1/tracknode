#!/usr/bin/env bash
# Deriva cada repository_mysql.go de seu repository_pg.go. O sqlc gera tipos de mesma forma nos
# dois dialetos; o que difere (SQL) vive em db/queries/<dialeto>/. Edite SEMPRE o arquivo _pg.go.
set -euo pipefail
cd "$(dirname "$0")/.."
for pg in internal/*/repository_pg.go; do
  my="${pg%_pg.go}_mysql.go"
  sed -e 's#dbgen/pg"#dbgen/mysql"#' \
      -e 's/dbpg/dbmysql/g' \
      -e 's/PGRepository/MySQLRepository/g' \
      -e 's/db\.Postgres/db.MySQL/g' \
      -e 's/PG(/MySQL(/g' \
      -e 's/no PostgreSQL (sqlc sobre database\/sql com pgx)/no MySQL 8.0, MySQL LTS e MariaDB LTS (sqlc sobre database\/sql)/' \
      "$pg" | sed '1i // Código derivado de repository_pg.go por scripts/derive-mysql-repos.sh. Não edite à mão.\n' > "$my"
  gofmt -w "$my"
  echo "derivado: $my"
done
