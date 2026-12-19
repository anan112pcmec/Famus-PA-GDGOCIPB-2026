package pg_models

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// dbErrStatus menerjemahkan error Postgres ke status HTTP sesuai kontrak di handler:
//
//	23505 unique_violation        -> 409 (email/nomor/wa_jid sudah ada, dst.)
//	23503 foreign_key_violation   -> 404 (user/induknya tidak ditemukan)
//	23502/23514 not_null / check  -> 400
//	kelas 22 (data exception)     -> 400 (enum salah, uuid/tanggal/angka rusak, teks kepanjangan)
//	lainnya                       -> 500
func dbErrStatus(err error) int {
	if err == nil {
		return http.StatusOK
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch {
		case pgErr.Code == "23505":
			return http.StatusConflict
		case pgErr.Code == "23503":
			return http.StatusNotFound
		case pgErr.Code == "23502", pgErr.Code == "23514":
			return http.StatusBadRequest
		case strings.HasPrefix(pgErr.Code, "22"):
			return http.StatusBadRequest
		}
	}

	return http.StatusInternalServerError
}
