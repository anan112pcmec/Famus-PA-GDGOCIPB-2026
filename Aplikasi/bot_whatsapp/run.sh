#!/usr/bin/env bash
# =====================================================================
# run.sh — satu perintah untuk menjalankan bot-whatsapp.
#
#   ./run.sh          cek .env -> nyalakan Postgres wmstore (Docker)
#                     -> tunggu siap -> pastikan user & DB ada -> build & jalankan bot
#   ./run.sh dev      sama seperti ./run.sh, tapi langsung go run tanpa build
#   ./run.sh infra    hanya nyalakan Postgres Docker, bot tidak dijalankan
#   ./run.sh down     matikan infra (data tetap aman di volume)
#   ./run.sh reset    matikan infra + HAPUS SEMUA DATA (minta konfirmasi)
#   ./run.sh help     tampilkan bantuan ini
#
# Sumber konfigurasi cuma satu: file .env di folder ini.
# docker-compose.yml membaca .env otomatis, aplikasi Go membacanya lewat godotenv,
# dan skrip ini membacanya untuk validasi + menunggu service siap + memastikan user & DB ada.
# Ctrl+C menghentikan bot dengan rapi; container infra tetap hidup (matikan dengan ./run.sh down).
# =====================================================================
set -Eeuo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")"

ENV_FILE=".env"
ENV_EXAMPLE=".env.example"
DB_SERVICE="wmstore-db"
ADMIN_STATE_FILE="/var/lib/postgresql/.wmstore_admin_user"
WAIT_TIMEOUT=120   # detik, per service
DEBUG="${DEBUG:-0}"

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
dbg()  {
  if [[ "$DEBUG" == "1" ]]; then
    printf '%s[dbg]%s %s\n' "$C_YELLOW" "$C_OFF" "$*" >&2
  fi
}

mask_secret() {
  local v="$1"
  if [[ -z "$v" ]]; then printf '(kosong)'; else printf '*** (len=%d)' "${#v}"; fi
}

usage() { sed -n '2,17p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; }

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

# env_set KEY VALUE — ganti nilai KEY di .env (atau tambahkan kalau belum ada), tanpa menyentuh baris lain.
env_set() {
  local key="$1" val="$2" tmp
  val="$(sanitize_env_val "$val")"
  dbg "env_set: $key"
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
# autofill_credentials — isi otomatis nilai Postgres yang kosong / masih placeholder 'isi_...' di .env.
autofill_credentials() {
  local key val gen filled=0
  for key in POSTGRES_DB_USER POSTGRES_DB_NAME POSTGRES_DB_PORT POSTGRES_DB_PASS; do
    val="$(env_get "$key")"
    if [[ "$key" == "POSTGRES_DB_PASS" ]]; then
      dbg "autofill_credentials: cek $key -> $(mask_secret "$val")"
    else
      dbg "autofill_credentials: cek $key -> '$val'"
    fi
    if [[ -n "$val" && "$val" != isi_* ]]; then continue; fi
    case "$key" in
      POSTGRES_DB_USER) gen="murot_pa_user" ;;
      POSTGRES_DB_NAME) gen="wmstore" ;;
      POSTGRES_DB_PORT) gen="5431" ;;
      POSTGRES_DB_PASS) gen="$(rand_str 24)" ;;
    esac
    env_set "$key" "$gen"
    if [[ "$key" == "POSTGRES_DB_PASS" ]]; then
      warn "$key kosong/placeholder -> diisi otomatis di $ENV_FILE (lihat langsung di $ENV_FILE)"
    else
      warn "$key kosong/placeholder -> diisi otomatis di $ENV_FILE dengan '$gen'"
    fi
    filled=1
  done
  if (( filled == 1 )); then
    warn "Konfigurasi Postgres baru dibuat. Kalau volume sudah ada dengan user berbeda dan belum tercatat, jalankan ./run.sh reset."
  fi
}

# export_compose_env — hapus sisa env shell lalu kirim nilai terbaru dari .env ke docker compose.
# CORE_API_URL sengaja hanya di-unset (tidak di-export ulang) supaya Git Bash / MSYS2 tidak mengubah
# nilai '/api/v1' menjadi path Windows ('C:/Program Files/Git/api/v1') saat memanggil binary Go.
export_compose_env() {
  local key val
  unset POSTGRES_DB_USER POSTGRES_DB_PASS POSTGRES_DB_NAME POSTGRES_DB_PORT POSTGRES_TIMEZONE \
        POSTGRES_DB_DOMAIN POSTGRES_SSL_MODE HTTP_ROUTER_PORT WEBSOCKET_PORT \
        CORE_API_SCHEME CORE_API_DOMAIN CORE_API_PORT CORE_API_URL

  for key in POSTGRES_DB_USER POSTGRES_DB_PASS POSTGRES_DB_NAME POSTGRES_DB_PORT POSTGRES_TIMEZONE \
             POSTGRES_DB_DOMAIN POSTGRES_SSL_MODE HTTP_ROUTER_PORT WEBSOCKET_PORT \
             CORE_API_SCHEME CORE_API_DOMAIN CORE_API_PORT; do
    val="$(env_get "$key")"
    if [[ "$key" == "POSTGRES_TIMEZONE" && -z "$val" ]]; then
      val="Asia/Jakarta"
    fi
    if [[ -n "$val" ]]; then
      export "$key=$val"
      if [[ "$key" == "POSTGRES_DB_PASS" ]]; then
        dbg "export_compose_env: export $key=$(mask_secret "$val")"
      else
        dbg "export_compose_env: export $key='$val'"
      fi
    else
      dbg "export_compose_env: skip $key (kosong di $ENV_FILE)"
    fi
  done
}

ensure_env() {
  dbg "ensure_env: ENV_FILE=$ENV_FILE ENV_EXAMPLE=$ENV_EXAMPLE"
  if [[ ! -f "$ENV_FILE" ]]; then
    [[ -f "$ENV_EXAMPLE" ]] || die "$ENV_FILE dan $ENV_EXAMPLE sama-sama tidak ada."
    cp "$ENV_EXAMPLE" "$ENV_FILE"
    die "$ENV_FILE belum ada, sudah dibuatkan dari $ENV_EXAMPLE. Isi dulu nilai yang masih kosong/placeholder, lalu jalankan ./run.sh lagi."
  fi

  local errors=0 key val http_port ws_port scheme_lc
  autofill_credentials

  val="$(env_get POSTGRES_DB_PORT)"
  dbg "ensure_env: POSTGRES_DB_PORT='$val'"
  if [[ -n "$val" && ! "$val" =~ ^[0-9]{2,5}$ ]]; then
    warn "POSTGRES_DB_PORT harus berupa angka port tanpa ':' (sekarang '$val')"; errors=1
  fi

  for key in HTTP_ROUTER_PORT WEBSOCKET_PORT; do
    val="$(env_get "$key")"
    dbg "ensure_env: $key='$val'"
    if [[ -n "$val" && ! "$val" =~ ^:?[0-9]{2,5}$ ]]; then
      warn "$key harus berupa angka port (sekarang '$val')"; errors=1
    fi
  done

  http_port="$(env_get HTTP_ROUTER_PORT)"; http_port="${http_port#:}"
  ws_port="$(env_get WEBSOCKET_PORT)";     ws_port="${ws_port#:}"
  if [[ -n "$http_port" && -n "$ws_port" && "$http_port" == "$ws_port" ]]; then
    warn "HTTP_ROUTER_PORT dan WEBSOCKET_PORT tidak boleh sama (keduanya '$http_port')"; errors=1
  fi

  if grep -nE '^[A-Z_][A-Z0-9_]*[[:space:]]+=|^[A-Z_][A-Z0-9_]*=[[:space:]]+[^[:space:]]' "$ENV_FILE" >/dev/null 2>&1; then
    warn "Ada baris di $ENV_FILE dengan spasi di sekitar '=' (hapus spasinya):"
    grep -nE '^[A-Z_][A-Z0-9_]*[[:space:]]+=|^[A-Z_][A-Z0-9_]*=[[:space:]]+[^[:space:]]' "$ENV_FILE" >&2 || true
    errors=1
  fi

  val="$(env_get POSTGRES_DB_DOMAIN)"
  dbg "ensure_env: POSTGRES_DB_DOMAIN='$val'"
  case "$val" in
    ""|localhost|127.0.0.1) ;;
    *) warn "POSTGRES_DB_DOMAIN='$val' bukan lokal — container Docker lokal tidak akan dipakai oleh bot." ;;
  esac

  val="$(env_get CORE_API_SCHEME)"
  dbg "ensure_env: CORE_API_SCHEME='$val'"
  scheme_lc="$(printf '%s' "$val" | tr '[:upper:]' '[:lower:]')"
  if [[ -z "$val" || "$val" == "CORE_API_SCHEME" || "$val" == isi_* ]]; then
    warn "CORE_API_SCHEME masih kosong atau bernilai placeholder ('$val')."
  elif [[ "$scheme_lc" != "http" && "$scheme_lc" != "https" ]]; then
    warn "CORE_API_SCHEME harus http atau https (sekarang '$val')"; errors=1
  fi

  val="$(env_get CORE_API_DOMAIN)"
  dbg "ensure_env: CORE_API_DOMAIN='$val'"
  if [[ -z "$val" || "$val" == "CORE_API_DOMAIN" || "$val" == isi_* ]]; then
    warn "CORE_API_DOMAIN masih kosong atau bernilai placeholder ('$val')."
  fi

  val="$(env_get CORE_API_PORT)"
  dbg "ensure_env: CORE_API_PORT='$val'"
  if [[ "$val" == "CORE_API_PORT" || "$val" == isi_* ]]; then
    warn "CORE_API_PORT masih bernilai placeholder ('$val')."
  elif [[ -n "$val" && ! "$val" =~ ^:?[0-9]{2,5}$ ]]; then
    warn "CORE_API_PORT harus berupa angka port (sekarang '$val')"; errors=1
  fi

  val="$(env_get CORE_API_URL)"
  dbg "ensure_env: CORE_API_URL='$val'"
  if [[ "$val" == "CORE_API_URL" || "$val" == isi_* ]]; then
    warn "CORE_API_URL masih bernilai placeholder ('$val')."
  elif [[ -n "$val" && "$val" != /* ]]; then
    warn "CORE_API_URL sebaiknya diawali '/' (sekarang '$val')."
  fi

  val="$(env_get POSTGRES_TIMEZONE Asia/Jakarta)"
  dbg "ensure_env: POSTGRES_TIMEZONE='$val'"

  (( errors == 0 )) || die "Perbaiki $ENV_FILE dulu, lalu jalankan ./run.sh lagi."
  ok "$ENV_FILE valid"
  export_compose_env
}

# ---------- docker ----------
compose_check() {
  local err_file
  err_file="$(mktemp)"
  dbg "compose_check: menjalankan '${COMPOSE[*]} config -q'"
  if ! "${COMPOSE[@]}" config -q 2>"$err_file"; then
    cat "$err_file" >&2
    rm -f "$err_file"
    die "docker-compose.yml tidak cocok dengan $ENV_FILE (lihat pesan di atas)."
  fi
  rm -f "$err_file"
  ok "docker-compose.yml sinkron dengan $ENV_FILE"
}

infra_up() {
  info "Menyalakan Postgres wmstore ($DB_SERVICE) ..."
  dbg "infra_up: user='${POSTGRES_DB_USER:-}' pass=$(mask_secret "${POSTGRES_DB_PASS:-}") db='${POSTGRES_DB_NAME:-}' port='${POSTGRES_DB_PORT:-}' tz='${POSTGRES_TIMEZONE:-}'"
  "${COMPOSE[@]}" up -d --remove-orphans
}

# compose_exec — cegah Git Bash / MSYS2 mengubah path container (/var/...) menjadi path Windows (C:/Program Files/Git/...).
compose_exec() {
  MSYS_NO_PATHCONV=1 MSYS2_ARG_CONV_EXCL='*' "${COMPOSE[@]}" exec -T "$@"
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

PG_ADMIN_USER=""
PG_ADMIN_TCP=0

# psql_probe ROLE PASS USE_TCP — tes apakah ROLE bisa terhubung ke DB 'postgres'.
psql_probe() {
  local role="$1" pass="$2" use_tcp="$3"
  if [[ "$use_tcp" == "1" ]]; then
    compose_exec -e PGPASSWORD="$pass" "$DB_SERVICE" \
      psql -h 127.0.0.1 -p 5432 -v ON_ERROR_STOP=1 -U "$role" -d postgres -c "SELECT 1;" >/dev/null 2>&1
  else
    compose_exec "$DB_SERVICE" \
      psql -v ON_ERROR_STOP=1 -U "$role" -d postgres -c "SELECT 1;" >/dev/null 2>&1
  fi
}

# detect_pg_admin_role DB_USER DB_PASS — cari role superuser aktif di volume saat ini.
detect_pg_admin_role() {
  local db_user="$1" db_pass="$2" saved_user=""
  PG_ADMIN_USER=""
  PG_ADMIN_TCP=0

  # 1. Coba db_user lewat local Unix socket (default trust di image resmi postgres).
  if psql_probe "$db_user" "" 0; then
    PG_ADMIN_USER="$db_user"; return 0
  fi

  # 2. Jika POSTGRES_DB_USER berubah di .env, coba role terakhir yang tersimpan di volume.
  saved_user="$(compose_exec -e STATE_FILE="$ADMIN_STATE_FILE" "$DB_SERVICE" \
    sh -c 'cat "$STATE_FILE" 2>/dev/null || true' | tr -d '\r\n' || true)"
  if [[ -n "$saved_user" && "$saved_user" != "$db_user" ]]; then
    dbg "detect_pg_admin_role: mencoba saved_user='$saved_user'"
    if psql_probe "$saved_user" "" 0; then
      PG_ADMIN_USER="$saved_user"; return 0
    fi
  fi

  # 3. Fallback ke role 'postgres' jika volume awal dibuat dengan user default.
  if [[ "$db_user" != "postgres" && "$saved_user" != "postgres" ]]; then
    if psql_probe "postgres" "" 0; then
      PG_ADMIN_USER="postgres"; return 0
    fi
  fi

  # 4. Fallback TCP jika auth local socket sudah diperketat.
  if [[ -n "$db_pass" ]] && psql_probe "$db_user" "$db_pass" 1; then
    PG_ADMIN_USER="$db_user"; PG_ADMIN_TCP=1; return 0
  fi

  return 1
}

# ensure_postgres_db — pastikan user/role, password, dan database POSTGRES_DB_NAME sinkron dengan .env.
ensure_postgres_db() {
  local db_name db_user db_pass exists
  local -a tcp_args=() env_args=()

  db_name="$(env_get POSTGRES_DB_NAME)"
  db_user="$(env_get POSTGRES_DB_USER murot_pa_user)"
  db_pass="$(env_get POSTGRES_DB_PASS)"

  dbg "ensure_postgres_db: user='$db_user' pass=$(mask_secret "$db_pass") db='$db_name'"

  if [[ -z "$db_name" ]]; then
    warn "POSTGRES_DB_NAME kosong di $ENV_FILE; lewati pembuatan DB otomatis."
    return 0
  fi

  info "Memastikan user '$db_user' dan database '$db_name' sinkron di Postgres ..."

  if ! detect_pg_admin_role "$db_user" "$db_pass"; then
    die "Role superuser aktif tidak ditemukan di volume lama. Kembalikan POSTGRES_DB_USER ke user awal atau jalankan ./run.sh reset."
  fi
  dbg "ensure_postgres_db: admin_role='$PG_ADMIN_USER' via_tcp=$PG_ADMIN_TCP"

  if (( PG_ADMIN_TCP == 1 )); then
    tcp_args=(-h 127.0.0.1 -p 5432)
    env_args+=(-e "PGPASSWORD=$db_pass")
  fi

  # Pakai \getenv + format(%I / %L) + \gexec agar karakter khusus di password/nama DB aman di-escape
  # dan password tidak muncul di argumen command line psql.
  compose_exec "${env_args[@]+"${env_args[@]}"}" \
    -e DB_USER="$db_user" -e DB_PASS="$db_pass" \
    "$DB_SERVICE" \
    psql "${tcp_args[@]+"${tcp_args[@]}"}" -q -v ON_ERROR_STOP=1 -U "$PG_ADMIN_USER" -d postgres <<'SQL'
\getenv db_user DB_USER
\getenv db_pass DB_PASS

SELECT format('CREATE ROLE %I WITH LOGIN SUPERUSER PASSWORD %L', :'db_user', :'db_pass')
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = :'db_user')
\gexec

SELECT format('ALTER ROLE %I WITH LOGIN SUPERUSER PASSWORD %L', :'db_user', :'db_pass')
WHERE EXISTS (SELECT 1 FROM pg_roles WHERE rolname = :'db_user')
\gexec
SQL

  exists="$(compose_exec "${env_args[@]+"${env_args[@]}"}" \
    -e DB_NAME="$db_name" \
    "$DB_SERVICE" \
    psql "${tcp_args[@]+"${tcp_args[@]}"}" -tA -v ON_ERROR_STOP=1 -U "$PG_ADMIN_USER" -d postgres <<'SQL'
\getenv db_name DB_NAME
SELECT 1 FROM pg_database WHERE datname = :'db_name';
SQL
  )"
  exists="$(printf '%s' "$exists" | tr -d '[:space:]')"
  dbg "ensure_postgres_db: exists='$exists' untuk datname='$db_name'"

  if [[ "$exists" == "1" ]]; then
    compose_exec "${env_args[@]+"${env_args[@]}"}" \
      -e DB_NAME="$db_name" -e DB_USER="$db_user" \
      "$DB_SERVICE" \
      psql "${tcp_args[@]+"${tcp_args[@]}"}" -q -v ON_ERROR_STOP=1 -U "$PG_ADMIN_USER" -d postgres <<'SQL'
\getenv db_name DB_NAME
\getenv db_user DB_USER
SELECT format('ALTER DATABASE %I OWNER TO %I', :'db_name', :'db_user')
\gexec
SQL
    ok "Database '$db_name' sudah ada (owner disinkronkan ke '$db_user')"
  else
    compose_exec "${env_args[@]+"${env_args[@]}"}" \
      -e DB_NAME="$db_name" -e DB_USER="$db_user" \
      "$DB_SERVICE" \
      psql "${tcp_args[@]+"${tcp_args[@]}"}" -q -v ON_ERROR_STOP=1 -U "$PG_ADMIN_USER" -d postgres <<'SQL'
\getenv db_name DB_NAME
\getenv db_user DB_USER
SELECT format('CREATE DATABASE %I OWNER %I', :'db_name', :'db_user')
\gexec
SQL
    ok "Database '$db_name' berhasil dibuat dengan owner '$db_user'"
  fi

  # Verifikasi login TCP sungguhan agar sesuai koneksi dari host Go.
  compose_exec -e PGPASSWORD="$db_pass" "$DB_SERVICE" \
    psql -h 127.0.0.1 -p 5432 -v ON_ERROR_STOP=1 -U "$db_user" -d "$db_name" -c "SELECT 1;" >/dev/null
  ok "Koneksi TCP Postgres terverifikasi (user='$db_user', db='$db_name')"

  # Simpan role aktif di volume untuk kebutuhan perubahan POSTGRES_DB_USER berikutnya.
  compose_exec -e DB_USER="$db_user" -e STATE_FILE="$ADMIN_STATE_FILE" "$DB_SERVICE" \
    sh -eu -c 'printf "%s" "$DB_USER" > "$STATE_FILE" && chmod 600 "$STATE_FILE"'

  if [[ "$DEBUG" == "1" ]]; then
    dbg "ensure_postgres_db: daftar pg_database saat ini:"
    compose_exec -e PGPASSWORD="$db_pass" "$DB_SERVICE" \
      psql -h 127.0.0.1 -p 5432 -tA -U "$db_user" -d postgres \
      -c "SELECT datname || ':' || pg_get_userbyid(datdba) FROM pg_database WHERE datistemplate = false;" >&2 || true
  fi
}

# ---------- aplikasi ----------
run_api() {
  local mode="${1:-build}"
  command -v go >/dev/null 2>&1 || die "Go belum terpasang / tidak ada di PATH."
  [[ -f "cmd/bot/main.go" ]] || die "cmd/bot/main.go tidak ditemukan di $(pwd)."

  local http_port ws_port pg_domain pg_port pg_db pg_user tz core_api_scheme core_api_domain core_api_port core_api_path core_api_host core_api_url=""
  http_port="$(env_get HTTP_ROUTER_PORT)"; http_port="${http_port#:}"
  ws_port="$(env_get WEBSOCKET_PORT)";     ws_port="${ws_port#:}"
  [[ -n "$http_port" ]] || die "HTTP_ROUTER_PORT wajib diisi di $ENV_FILE sebelum menjalankan bot."
  [[ -n "$ws_port" ]]   || die "WEBSOCKET_PORT wajib diisi di $ENV_FILE sebelum menjalankan bot."

  if [[ "$mode" != "dev" ]]; then
    mkdir -p bin
    info "Build bot-whatsapp ..."
    go build -o bin/bot-whatsapp ./cmd/bot
    ok "Build selesai"
  fi

  pg_domain="$(env_get POSTGRES_DB_DOMAIN localhost)"
  pg_port="$(env_get POSTGRES_DB_PORT 5431)"
  pg_db="$(env_get POSTGRES_DB_NAME wmstore)"
  pg_user="$(env_get POSTGRES_DB_USER murot_pa_user)"
  tz="$(env_get POSTGRES_TIMEZONE Asia/Jakarta)"
  core_api_scheme="$(env_get CORE_API_SCHEME | tr '[:upper:]' '[:lower:]')"
  core_api_domain="$(env_get CORE_API_DOMAIN)"
  core_api_port="$(env_get CORE_API_PORT)"; core_api_port="${core_api_port#:}"
  core_api_path="$(env_get CORE_API_URL)"
  if [[ "$core_api_scheme" == "http" || "$core_api_scheme" == "https" ]] && [[ -n "$core_api_domain" && "$core_api_domain" != "None" && "$core_api_domain" != "CORE_API_DOMAIN" && "$core_api_domain" != isi_* ]]; then
    core_api_host="$core_api_domain"
    if [[ -n "$core_api_port" && "$core_api_port" != "None" && "$core_api_port" != "CORE_API_PORT" && "$core_api_port" != isi_* ]]; then
      if [[ "$core_api_host" == *:* && "$core_api_host" != \[*\] ]]; then
        core_api_host="[${core_api_host}]"
      fi
      core_api_host="${core_api_host}:${core_api_port}"
    fi
    core_api_url="${core_api_scheme}://${core_api_host}"
    if [[ -n "$core_api_path" && "$core_api_path" != "None" && "$core_api_path" != "CORE_API_URL" && "$core_api_path" != isi_* ]]; then
      while [[ "$core_api_path" == /* ]]; do core_api_path="${core_api_path#/}"; done
      while [[ "$core_api_path" == */ ]]; do core_api_path="${core_api_path%/}"; done
      if [[ -n "$core_api_path" ]]; then
        core_api_url="${core_api_url}/${core_api_path}"
      fi
    fi
  fi

  info "HTTP Router : http://localhost:${http_port}/api/v1"
  info "WebSocket   : ws://localhost:${ws_port}/aplikasi-bot"
  info "PostgreSQL  : ${pg_domain}:${pg_port}/${pg_db} (user=${pg_user}, tz=${tz})"
  if [[ -n "$core_api_url" ]]; then
    info "Core API    : ${core_api_url}"
  fi
  info "Ctrl+C untuk berhenti (infra Docker tetap hidup; matikan dengan ./run.sh down)"
  if [[ "$mode" == "dev" ]]; then
    info "Menjalankan bot-whatsapp dengan go run ./cmd/bot ..."
    exec go run ./cmd/bot
  else
    exec ./bin/bot-whatsapp
  fi
}

# ---------- main ----------
cmd="${1:-up}"
dbg "main: cmd='$cmd' args='$*'"
case "$cmd" in
  up|"")
    ensure_env; detect_compose; compose_check; infra_up
    wait_healthy "$DB_SERVICE"; ensure_postgres_db
    run_api
    ;;
  dev)
    ensure_env; detect_compose; compose_check; infra_up
    wait_healthy "$DB_SERVICE"; ensure_postgres_db
    run_api dev
    ;;
  infra)
    ensure_env; detect_compose; compose_check; infra_up
    wait_healthy "$DB_SERVICE"; ensure_postgres_db
    ok "Infra jalan. Jalankan bot sendiri dengan: go run ./cmd/bot"
    ;;
  down)
    ensure_env; detect_compose
    "${COMPOSE[@]}" down
    ok "Infra dimatikan (data tetap ada di volume)."
    ;;
  reset)
    ensure_env; detect_compose
    warn "Ini akan menghapus SEMUA data Postgres wmstore (volume Docker)."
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