#!/usr/bin/env bash
# =====================================================================
# run.sh — satu perintah untuk menjalankan core-api.
#
#   ./run.sh          cek .env -> nyalakan Postgres + Meilisearch + MinIO (Docker)
#                     -> tunggu semuanya siap -> pastikan user & DB ada -> build & jalankan API
#   ./run.sh dev      sama seperti ./run.sh, tapi langsung go run tanpa build
#   ./run.sh infra    hanya nyalakan infra Docker, API tidak dijalankan
#   ./run.sh down     matikan infra (data tetap aman di volume)
#   ./run.sh reset    matikan infra + HAPUS SEMUA DATA (minta konfirmasi)
#   ./run.sh help     tampilkan bantuan ini
#
# Sumber konfigurasi cuma satu: file .env di folder ini.
# docker-compose.yml membaca .env otomatis, aplikasi Go membacanya lewat godotenv,
# dan skrip ini membacanya untuk validasi + menunggu service siap + memastikan user & DB ada.
# Ctrl+C menghentikan API dengan rapi; container infra tetap hidup (matikan dengan ./run.sh down).
# =====================================================================
set -Eeuo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")"

ENV_FILE=".env"
ENV_EXAMPLE=".env.example"
WAIT_TIMEOUT=120   # detik, per service

# ---------- util ----------
if [[ -t 1 ]]; then
  C_RED=$'\033[31m'; C_GREEN=$'\033[32m'; C_YELLOW=$'\033[33m'; C_BLUE=$'\033[34m'; C_OFF=$'\033[0m'
else
  C_RED=""; C_GREEN=""; C_YELLOW=""; C_BLUE=""; C_OFF=""
fi
info() { printf '%s[run]%s %s\n'  "$C_BLUE"   "$C_OFF" "$*"; }
ok()   { printf '%s[ ok]%s %s\n'  "$C_GREEN"  "$C_OFF" "$*"; }
warn() { printf '%s[!!!]%s %s\n'  "$C_YELLOW" "$C_OFF" "$*" >&2; }
die()  { printf '%s[err]%s %s\n'  "$C_RED"    "$C_OFF" "$*" >&2; exit 1; }
dbg()  { printf '%s[dbg]%s %s\n'  "$C_YELLOW" "$C_OFF" "$*" >&2; }

usage() { sed -n '2,16p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; }

# sanitize_env_val VAL — buang CR, spasi tepi, dan kutip pembungkus (termasuk kutip tunggal berlebih).
sanitize_env_val() {
  local v="$1"
  v="${v//$'\r'/}"
  v="${v//$'\n'/}"
  v="${v#"${v%%[![:space:]]*}"}"
  v="${v%"${v##*[![:space:]]}"}"
  while [[ "$v" =~ ^\"(.*)\"$ ]] || [[ "$v" =~ ^\'(.*)\'$ ]]; do
    v="${BASH_REMATCH[1]}"
  done
  v="${v#\'}"
  v="${v%\'}"
  v="${v#\"}"
  v="${v%\"}"
  printf '%s' "$v"
}

# env_get KEY [DEFAULT] — baca nilai dari .env tanpa "source" (aman untuk karakter khusus di password).
env_get() {
  local line raw val
  line="$(grep -E "^$1=" "$ENV_FILE" | tail -n1 || true)"
  raw="${line#*=}"
  val="$(sanitize_env_val "$raw")"
  if [[ -z "$line" || -z "$val" ]]; then printf '%s' "${2:-}"; else printf '%s' "$val"; fi
}

# ---------- cek tool ----------
detect_compose() {
  dbg "detect_compose: cwd=$(pwd)"
  command -v docker >/dev/null 2>&1 || die "docker belum terpasang / tidak ada di PATH."
  dbg "detect_compose: docker binary=$(command -v docker)"
  docker info >/dev/null 2>&1       || die "Docker daemon tidak jalan. Nyalakan Docker Desktop / 'sudo systemctl start docker' dulu."
  if docker compose version >/dev/null 2>&1; then
    COMPOSE=(docker compose)
  elif command -v docker-compose >/dev/null 2>&1; then
    COMPOSE=(docker-compose)
  else
    die "'docker compose' (v2) atau 'docker-compose' tidak ditemukan."
  fi
  dbg "detect_compose: COMPOSE=${COMPOSE[*]}"
}

# ---------- .env ----------
ensure_env() {
  dbg "ensure_env: ENV_FILE=$ENV_FILE ENV_EXAMPLE=$ENV_EXAMPLE"
  if [[ ! -f "$ENV_FILE" ]]; then
    [[ -f "$ENV_EXAMPLE" ]] || die "$ENV_FILE dan $ENV_EXAMPLE sama-sama tidak ada."
    cp "$ENV_EXAMPLE" "$ENV_FILE"
    die "$ENV_FILE belum ada, sudah dibuatkan dari $ENV_EXAMPLE. Isi dulu nilai yang berawalan 'isi_', lalu jalankan ./run.sh lagi."
  fi

  local errors=0 key val scheme_lc
  autofill_credentials

  val="$(env_get MINIO_SECRET_KEY)"
  dbg "ensure_env: MINIO_SECRET_KEY='$val' (len=${#val})"
  if [[ -n "$val" && ${#val} -lt 8 ]];  then warn "MINIO_SECRET_KEY minimal 8 karakter (sekarang ${#val})";  errors=1; fi

  val="$(env_get MEILI_KEY)"
  dbg "ensure_env: MEILI_KEY='$val' (len=${#val})"
  if [[ -n "$val" && ${#val} -lt 16 ]]; then warn "MEILI_KEY minimal 16 karakter (sekarang ${#val})"; errors=1; fi

  for key in APPPORT MINIO_PORT MEILI_PORT POSTGRES_DB_PORT; do
    val="$(env_get "$key")"
    dbg "ensure_env: $key='$val'"
    if [[ -n "$val" && ! "$val" =~ ^:?[0-9]{2,5}$ ]]; then
      warn "$key harus berupa angka port (sekarang '$val')"; errors=1
    fi
  done

  if grep -nE '^[A-Z_][A-Z0-9_]*[[:space:]]+=|^[A-Z_][A-Z0-9_]*=[[:space:]]+[^[:space:]]' "$ENV_FILE" >/dev/null 2>&1; then
    warn "Ada baris di $ENV_FILE dengan spasi di sekitar '=' (hapus spasinya):"
    grep -nE '^[A-Z_][A-Z0-9_]*[[:space:]]+=|^[A-Z_][A-Z0-9_]*=[[:space:]]+[^[:space:]]' "$ENV_FILE" >&2 || true
    errors=1
  fi

  for key in POSTGRES_DB_DOMAIN MEILI_DOMAIN MINIO_DOMAIN; do
    val="$(env_get "$key")"
    dbg "ensure_env: $key='$val'"
    case "$val" in
      ""|localhost|127.0.0.1) ;;
      *) warn "$key='$val' bukan lokal — container Docker lokal tidak akan dipakai oleh API." ;;
    esac
  done

  val="$(env_get BOT_WHATSAPP_API_SCHEME)"
  dbg "ensure_env: BOT_WHATSAPP_API_SCHEME='$val'"
  scheme_lc="$(printf '%s' "$val" | tr '[:upper:]' '[:lower:]')"
  if [[ -z "$val" || "$val" == "BOT_WHATSAPP_API_SCHEME" || "$val" == isi_* ]]; then
    warn "BOT_WHATSAPP_API_SCHEME masih kosong atau bernilai placeholder ('$val') — default di API: http."
  elif [[ "$scheme_lc" != "http" && "$scheme_lc" != "https" ]]; then
    warn "BOT_WHATSAPP_API_SCHEME harus http atau https (sekarang '$val')"; errors=1
  fi

  val="$(env_get BOT_WHATSAPP_DOMAIN)"
  dbg "ensure_env: BOT_WHATSAPP_DOMAIN='$val'"
  if [[ -z "$val" || "$val" == "BOT_WHATSAPP_DOMAIN" || "$val" == isi_* ]]; then
    warn "BOT_WHATSAPP_DOMAIN masih kosong atau bernilai placeholder ('$val') — default di API: 127.0.0.1."
  elif [[ "$val" == *"://"* || "$val" == */* ]]; then
    warn "BOT_WHATSAPP_DOMAIN cukup isi host/IP tanpa scheme atau path (sekarang '$val')"; errors=1
  fi

  val="$(env_get BOT_WHATSAPP_API_PORT)"
  dbg "ensure_env: BOT_WHATSAPP_API_PORT='$val'"
  if [[ "$val" == "BOT_WHATSAPP_API_PORT" || "$val" == isi_* ]]; then
    warn "BOT_WHATSAPP_API_PORT masih bernilai placeholder ('$val')."
  elif [[ -n "$val" && ! "$val" =~ ^:?[0-9]{2,5}$ ]]; then
    warn "BOT_WHATSAPP_API_PORT harus berupa angka port (sekarang '$val')"; errors=1
  fi

  val="$(env_get BOT_WHATSAPP_API_URL)"
  dbg "ensure_env: BOT_WHATSAPP_API_URL='$val'"
  if [[ "$val" == "BOT_WHATSAPP_API_URL" || "$val" == isi_* ]]; then
    warn "BOT_WHATSAPP_API_URL masih bernilai placeholder ('$val')."
  elif [[ -n "$val" && "$val" != /* ]]; then
    warn "BOT_WHATSAPP_API_URL sebaiknya diawali '/' (sekarang '$val')."
  fi

  val="$(env_get POSTGRES_TIMEZONE Asia/Jakarta)"
  dbg "ensure_env: POSTGRES_TIMEZONE='$val' quoted=$(printf '%q' "$val")"

  (( errors == 0 )) || die "Perbaiki $ENV_FILE dulu, lalu jalankan ./run.sh lagi."
  ok "$ENV_FILE valid"
  export_compose_env
}

# env_set KEY VALUE — ganti nilai KEY di .env (atau tambahkan kalau belum ada), tanpa menyentuh baris lain.
env_set() {
  local key="$1" val="$2" tmp
  val="$(sanitize_env_val "$val")"
  dbg "env_set: $key='$val'"
  tmp="$(mktemp)"
  if grep -qE "^${key}=" "$ENV_FILE"; then
    KEY="$key" VAL="$val" awk 'BEGIN{FS=OFS="="} $1==ENVIRON["KEY"]{print ENVIRON["KEY"] "=" ENVIRON["VAL"]; next} {print}' "$ENV_FILE" >"$tmp"
  else
    cat "$ENV_FILE" >"$tmp"; printf '%s=%s\n' "$key" "$val" >>"$tmp"
  fi
  cat "$tmp" >"$ENV_FILE"; rm -f "$tmp"
}

# rand_str PANJANG — string acak alfanumerik (aman untuk .env, DSN, dan URL).
rand_str() {
  ( set +o pipefail; head -c 256 /dev/urandom | base64 | tr -dc 'A-Za-z0-9' | head -c "$1" )
}

# autofill_credentials — isi otomatis kredensial yang kosong / masih placeholder 'isi_...' di .env.
autofill_credentials() {
  local key val gen filled=0
  for key in POSTGRES_DB_USER POSTGRES_DB_NAME POSTGRES_DB_PASS MINIO_ACCESS_KEY MINIO_SECRET_KEY MEILI_KEY; do
    val="$(env_get "$key")"
    dbg "autofill_credentials: cek $key -> '$val'"
    if [[ -n "$val" && "$val" != isi_* ]]; then continue; fi
    case "$key" in
      POSTGRES_DB_USER) gen="murot_pa_user" ;;
      POSTGRES_DB_NAME) gen="murot_pa_DB" ;;
      POSTGRES_DB_PASS) gen="$(rand_str 24)" ;;
      MINIO_ACCESS_KEY) gen="$(rand_str 16)" ;;
      MINIO_SECRET_KEY) gen="$(rand_str 32)" ;;
      MEILI_KEY)        gen="$(rand_str 32)" ;;
    esac
    env_set "$key" "$gen"
    warn "$key kosong/placeholder -> diisi otomatis di $ENV_FILE dengan '$gen'"
    filled=1
  done
  if (( filled == 1 )); then
    warn "Kredensial baru dibuat. Kalau volume Postgres/MinIO sudah pernah dibuat dengan kredensial lama, jalankan ./run.sh reset."
  fi
}

# export_compose_env — kirim nilai terbaru dari .env ke docker compose lewat environment.
# BOT_WHATSAPP_API_URL sengaja hanya di-unset (tidak di-export ulang) supaya Git Bash / MSYS2 tidak
# mengubah '/api/v1' menjadi path Windows ('C:/Program Files/Git/api/v1') saat menjalankan binary Go.
export_compose_env() {
  local key val
  unset BOT_WHATSAPP_API_SCHEME BOT_WHATSAPP_DOMAIN BOT_WHATSAPP_API_PORT BOT_WHATSAPP_API_URL
  for key in POSTGRES_DB_USER POSTGRES_DB_PASS POSTGRES_DB_NAME POSTGRES_DB_PORT POSTGRES_TIMEZONE \
             POSTGRES_DB_DOMAIN MEILI_KEY MEILI_PORT MEILI_DOMAIN MINIO_ACCESS_KEY MINIO_SECRET_KEY MINIO_PORT MINIO_DOMAIN APPPORT \
             BOT_WHATSAPP_API_SCHEME BOT_WHATSAPP_DOMAIN BOT_WHATSAPP_API_PORT; do
    val="$(env_get "$key")"
    if [[ "$key" == "POSTGRES_TIMEZONE" && -z "$val" ]]; then
      val="Asia/Jakarta"
    fi
    if [[ -n "$val" ]]; then
      export "$key=$val"
      dbg "export_compose_env: export $key='$val' (quoted=$(printf '%q' "$val"))"
    else
      dbg "export_compose_env: skip $key (kosong di $ENV_FILE)"
    fi
  done
}

# ---------- docker ----------
compose_check() {
  dbg "compose_check: menjalankan '${COMPOSE[*]} config -q'"
  if ! "${COMPOSE[@]}" config -q 2>/tmp/core-api-compose-check.err; then
    cat /tmp/core-api-compose-check.err >&2
    die "docker-compose.yml tidak cocok dengan $ENV_FILE (lihat pesan di atas)."
  fi
  ok "docker-compose.yml sinkron dengan $ENV_FILE"
}

infra_up() {
  info "Menyalakan Postgres, Meilisearch, MinIO ..."
  dbg "infra_up: POSTGRES_DB_USER='${POSTGRES_DB_USER:-}' POSTGRES_DB_PASS='${POSTGRES_DB_PASS:-}' POSTGRES_DB_NAME='${POSTGRES_DB_NAME:-}' POSTGRES_TIMEZONE='${POSTGRES_TIMEZONE:-}'"
  "${COMPOSE[@]}" up -d
}

# wait_healthy SERVICE — tunggu healthcheck container jadi 'healthy'.
wait_healthy() {
  local svc="$1" cid status waited=0
  info "Menunggu $svc siap ..."
  while (( waited < WAIT_TIMEOUT )); do
    cid="$("${COMPOSE[@]}" ps -q "$svc" 2>/dev/null || true)"
    if [[ -n "$cid" ]]; then
      status="$(docker inspect -f '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$cid" 2>/dev/null || true)"
      dbg "wait_healthy($svc): cid=$cid status=$status waited=${waited}s"
      case "$status" in
        healthy) ok "$svc siap"; return 0 ;;
        exited|dead) "${COMPOSE[@]}" logs --tail 30 "$svc" >&2 || true; die "$svc berhenti tiba-tiba." ;;
      esac
    else
      dbg "wait_healthy($svc): cid belum ada waited=${waited}s"
    fi
    sleep 2; waited=$(( waited + 2 ))
  done
  "${COMPOSE[@]}" logs --tail 30 "$svc" >&2 || true
  die "$svc belum siap setelah ${WAIT_TIMEOUT}s."
}

# psql_try_exec — jalankan SQL lewat user tertentu dan tampilkan log mentah jika gagal.
psql_try_exec() {
  local role="$1" pass="$2" target_db="$3" sql="$4" out rc=0
  dbg "psql_try_exec: role='$role' pass='$pass' db='$target_db' sql=$sql"
  if [[ -n "$pass" ]]; then
    out="$("${COMPOSE[@]}" exec -T -e PGPASSWORD="$pass" postgres \
      psql -v ON_ERROR_STOP=1 -U "$role" -d "$target_db" -c "$sql" 2>&1)" || rc=$?
  else
    out="$("${COMPOSE[@]}" exec -T postgres \
      psql -v ON_ERROR_STOP=1 -U "$role" -d "$target_db" -c "$sql" 2>&1)" || rc=$?
  fi
  dbg "psql_try_exec: rc=$rc output='$out'"
  if (( rc != 0 )); then
    warn "psql_try_exec gagal untuk role='$role' pada db='$target_db' (rc=$rc): $out"
    return "$rc"
  fi
  return 0
}

# psql_try_query — jalankan query dan cetak output murni ke stdout bila sukses.
psql_try_query() {
  local role="$1" pass="$2" target_db="$3" query="$4" out rc=0 clean
  dbg "psql_try_query: role='$role' pass='$pass' db='$target_db' query=$query"
  if [[ -n "$pass" ]]; then
    out="$("${COMPOSE[@]}" exec -T -e PGPASSWORD="$pass" postgres \
      psql -tAc "$query" -U "$role" -d "$target_db" 2>&1)" || rc=$?
  else
    out="$("${COMPOSE[@]}" exec -T postgres \
      psql -tAc "$query" -U "$role" -d "$target_db" 2>&1)" || rc=$?
  fi
  dbg "psql_try_query: rc=$rc raw_output='$out'"
  if (( rc != 0 )); then
    warn "psql_try_query gagal untuk role='$role' pada db='$target_db' (rc=$rc): $out"
    return "$rc"
  fi
  clean="$(printf '%s' "$out" | tr -d '[:space:]')"
  dbg "psql_try_query: clean_stdout='$clean'"
  printf '%s' "$clean"
  return 0
}

# psql_admin_exec SQL — coba pakai role 'postgres' dulu; jika gagal, coba pakai '$db_user' dengan '$db_pass'.
psql_admin_exec() {
  local sql="$1" db_user="$2" db_pass="$3" target_db="${4:-postgres}"
  if psql_try_exec "postgres" "" "$target_db" "$sql"; then
    dbg "psql_admin_exec: sukses via role 'postgres'"
    return 0
  fi
  warn "Koneksi role 'postgres' gagal/tidak ada, mencoba user '$db_user' dengan password '$db_pass' ..."
  if psql_try_exec "$db_user" "$db_pass" "$target_db" "$sql"; then
    dbg "psql_admin_exec: sukses via user '$db_user'"
    return 0
  fi
  die "Gagal menjalankan SQL di Postgres baik memakai role 'postgres' maupun user '$db_user' (pass='$db_pass')."
}

# psql_admin_query QUERY — coba pakai role 'postgres' dulu; jika gagal, coba pakai '$db_user' dengan '$db_pass'.
psql_admin_query() {
  local query="$1" db_user="$2" db_pass="$3" target_db="${4:-postgres}" res=""
  if res="$(psql_try_query "postgres" "" "$target_db" "$query")"; then
    dbg "psql_admin_query: sukses via role 'postgres' -> '$res'"
    printf '%s' "$res"
    return 0
  fi
  warn "Query via role 'postgres' gagal/tidak ada, mencoba user '$db_user' dengan password '$db_pass' ..."
  if res="$(psql_try_query "$db_user" "$db_pass" "$target_db" "$query")"; then
    dbg "psql_admin_query: sukses via user '$db_user' -> '$res'"
    printf '%s' "$res"
    return 0
  fi
  die "Gagal menjalankan query di Postgres baik memakai role 'postgres' maupun user '$db_user' (pass='$db_pass')."
}

# ensure_postgres_db — pastikan user/role, password, dan database POSTGRES_DB_NAME ada di Postgres.
ensure_postgres_db() {
  local db_name db_user db_pass exists q_db_lit q_db_id q_user_lit q_user_id q_pass_lit
  db_name="$(env_get POSTGRES_DB_NAME)"
  db_user="$(env_get POSTGRES_DB_USER murot_pa_user)"
  db_pass="$(env_get POSTGRES_DB_PASS)"

  dbg "ensure_postgres_db: POSTGRES_DB_USER='$db_user' POSTGRES_DB_NAME='$db_name' POSTGRES_DB_PASS='$db_pass'"

  if [[ -z "$db_name" ]]; then
    warn "POSTGRES_DB_NAME kosong di $ENV_FILE; lewati pembuatan DB otomatis."
    return 0
  fi

  q_db_lit="${db_name//\'/\'\'}"
  q_db_id="\"${db_name//\"/\"\"}\""
  q_user_lit="${db_user//\'/\'\'}"
  q_user_id="\"${db_user//\"/\"\"}\""
  q_pass_lit="${db_pass//\'/\'\'}"

  info "Memastikan user '$db_user' (pass='$db_pass') dan database '$db_name' ada di Postgres ..."

  psql_admin_exec "DO \$\$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '${q_user_lit}') THEN
    CREATE ROLE ${q_user_id} WITH LOGIN SUPERUSER PASSWORD '${q_pass_lit}';
  ELSE
    ALTER ROLE ${q_user_id} WITH LOGIN SUPERUSER PASSWORD '${q_pass_lit}';
  END IF;
END
\$\$;" "$db_user" "$db_pass" postgres

  exists="$(psql_admin_query "SELECT 1 FROM pg_database WHERE datname = '${q_db_lit}'" "$db_user" "$db_pass" postgres)"
  dbg "ensure_postgres_db: exists='$exists' untuk datname='$db_name'"

  if [[ "$exists" == "1" ]]; then
    psql_admin_exec "ALTER DATABASE ${q_db_id} OWNER TO ${q_user_id};" "$db_user" "$db_pass" postgres
    ok "Database '$db_name' sudah ada (owner disinkronkan ke '$db_user')"
  else
    psql_admin_exec "CREATE DATABASE ${q_db_id} OWNER ${q_user_id};" "$db_user" "$db_pass" postgres
    ok "Database '$db_name' berhasil dibuat dengan owner '$db_user'"
  fi

  dbg "ensure_postgres_db: daftar pg_database saat ini:"
  psql_admin_query "SELECT datname || ':' || pg_get_userbyid(datdba) FROM pg_database WHERE datistemplate = false;" "$db_user" "$db_pass" postgres || true
}

# MinIO tidak punya healthcheck di compose (image distroless) -> cek dari host.
wait_minio() {
  local port waited=0
  port="$(env_get MINIO_PORT 9000)"
  info "Menunggu minio siap ..."
  dbg "wait_minio: MINIO_PORT='$port' MINIO_ACCESS_KEY='$(env_get MINIO_ACCESS_KEY)' MINIO_SECRET_KEY='$(env_get MINIO_SECRET_KEY)'"
  while (( waited < WAIT_TIMEOUT )); do
    if command -v curl >/dev/null 2>&1; then
      if curl -fsS -o /dev/null "http://127.0.0.1:${port}/minio/health/live" 2>/dev/null; then ok "minio siap"; return 0; fi
    elif (exec 3<>"/dev/tcp/127.0.0.1/${port}") 2>/dev/null; then
      ok "minio siap (port ${port} terbuka)"; return 0
    fi
    sleep 2; waited=$(( waited + 2 ))
  done
  "${COMPOSE[@]}" logs --tail 30 minio >&2 || true
  die "minio belum siap setelah ${WAIT_TIMEOUT}s."
}

# ---------- aplikasi ----------
run_api() {
  local mode="${1:-build}"
  command -v go >/dev/null 2>&1 || die "Go belum terpasang / tidak ada di PATH (go.mod membutuhkan Go 1.26)."
  if [[ "$mode" != "dev" ]]; then
    mkdir -p bin
    info "Build core-api ..."
    go build -o bin/core-api ./cmd/api
    ok "Build selesai"
  fi

  local port tz bot_scheme bot_domain bot_port bot_path bot_host bot_api_url=""
  port="$(env_get APPPORT 8080)"; port="${port#:}"
  tz="$(env_get POSTGRES_TIMEZONE Asia/Jakarta)"
  bot_scheme="$(env_get BOT_WHATSAPP_API_SCHEME http | tr '[:upper:]' '[:lower:]')"
  bot_domain="$(env_get BOT_WHATSAPP_DOMAIN 127.0.0.1)"
  bot_port="$(env_get BOT_WHATSAPP_API_PORT 8081)"; bot_port="${bot_port#:}"
  bot_path="$(env_get BOT_WHATSAPP_API_URL /api/v1)"

  if [[ "$bot_scheme" == "http" || "$bot_scheme" == "https" ]] && [[ -n "$bot_domain" && "$bot_domain" != "BOT_WHATSAPP_DOMAIN" && "$bot_domain" != isi_* && "$bot_domain" != *"://"* && "$bot_domain" != */* ]]; then
    bot_host="$bot_domain"
    if [[ -n "$bot_port" && "$bot_port" != "BOT_WHATSAPP_API_PORT" && "$bot_port" != isi_* ]]; then
      if [[ "$bot_host" == *:* && "$bot_host" != \[*\] ]]; then
        bot_host="[${bot_host}]"
      fi
      bot_host="${bot_host}:${bot_port}"
    fi
    bot_api_url="${bot_scheme}://${bot_host}"
    if [[ -n "$bot_path" && "$bot_path" != "BOT_WHATSAPP_API_URL" && "$bot_path" != isi_* ]]; then
      while [[ "$bot_path" == /* ]]; do bot_path="${bot_path#/}"; done
      while [[ "$bot_path" == */ ]]; do bot_path="${bot_path%/}"; done
      if [[ -n "$bot_path" ]]; then
        bot_api_url="${bot_api_url}/${bot_path}"
      fi
    fi
  fi

  dbg "run_api: mode='$mode' APPPORT='$port' POSTGRES_TIMEZONE='$tz' (quoted=$(printf '%q' "$tz")) BOT_WHATSAPP_API_URL='$bot_api_url' MEILI_KEY='$(env_get MEILI_KEY)' POSTGRES_DB_USER='$(env_get POSTGRES_DB_USER)' POSTGRES_DB_PASS='$(env_get POSTGRES_DB_PASS)' POSTGRES_DB_NAME='$(env_get POSTGRES_DB_NAME)'"
  info "API  : http://localhost:${port}/api/v1   |   health: http://localhost:${port}/health"
  info "MinIO console: http://localhost:9001   |   Meilisearch: http://localhost:$(env_get MEILI_PORT 7700)"
  if [[ -n "$bot_api_url" ]]; then
    info "Bot WA API: ${bot_api_url}"
  fi
  info "Ctrl+C untuk berhenti (infra Docker tetap hidup; matikan dengan ./run.sh down)"
  if [[ "$mode" == "dev" ]]; then
    info "Menjalankan core-api dengan go run ./cmd/api ..."
    exec go run ./cmd/api
  else
    exec ./bin/core-api
  fi
}

# ---------- main ----------
cmd="${1:-up}"
dbg "main: cmd='$cmd' args='$*'"
case "$cmd" in
  up|"")
    ensure_env; detect_compose; compose_check; infra_up
    wait_healthy postgres; ensure_postgres_db; wait_healthy meilisearch; wait_minio
    run_api
    ;;
  dev)
    ensure_env; detect_compose; compose_check; infra_up
    wait_healthy postgres; ensure_postgres_db; wait_healthy meilisearch; wait_minio
    run_api dev
    ;;
  infra)
    ensure_env; detect_compose; compose_check; infra_up
    wait_healthy postgres; ensure_postgres_db; wait_healthy meilisearch; wait_minio
    ok "Infra jalan. Jalankan API sendiri dengan: go run ./cmd/api"
    ;;
  down)
    ensure_env; detect_compose
    "${COMPOSE[@]}" down
    ok "Infra dimatikan (data tetap ada di volume)."
    ;;
  reset)
    ensure_env; detect_compose
    warn "Ini akan menghapus SEMUA data Postgres, Meilisearch, dan MinIO (volume Docker)."
    read -r -p "Ketik 'hapus' untuk lanjut: " confirm
    [[ "$confirm" == "hapus" ]] || die "Dibatalkan."
    "${COMPOSE[@]}" down -v
    ok "Infra dimatikan dan semua data dihapus."
    ;;
  help|-h|--help)
    usage
    ;;
  *)
    usage; die "Perintah tidak dikenal: $cmd"
    ;;
esac