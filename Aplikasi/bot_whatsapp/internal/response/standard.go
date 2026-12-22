package response

import "net/http"

var pesanStatus = map[int]string{
	// 1xx Informational
	http.StatusContinue:           "Lanjutkan permintaan",
	http.StatusSwitchingProtocols: "Mengganti protokol",
	http.StatusProcessing:         "Permintaan sedang diproses",
	http.StatusEarlyHints:         "Petunjuk awal dikirim",

	// 2xx Success
	http.StatusOK:                   "Berhasil",
	http.StatusCreated:              "Berhasil dibuat",
	http.StatusAccepted:             "Permintaan diterima untuk diproses",
	http.StatusNonAuthoritativeInfo: "Informasi dari sumber pihak ketiga",
	http.StatusNoContent:            "Berhasil tanpa konten",
	http.StatusResetContent:         "Berhasil, silakan reset tampilan",
	http.StatusPartialContent:       "Konten sebagian berhasil dikirim",
	http.StatusMultiStatus:          "Beberapa status berhasil dilaporkan",
	http.StatusAlreadyReported:      "Sudah dilaporkan sebelumnya",
	http.StatusIMUsed:               "Berhasil dengan pemrosesan tambahan",

	// 3xx Redirection
	http.StatusMultipleChoices:   "Tersedia beberapa pilihan",
	http.StatusMovedPermanently:  "Dipindahkan secara permanen",
	http.StatusFound:             "Dialihkan sementara",
	http.StatusSeeOther:          "Lihat sumber daya lainnya",
	http.StatusNotModified:       "Konten belum berubah",
	http.StatusUseProxy:          "Gunakan proxy",
	http.StatusTemporaryRedirect: "Pengalihan sementara",
	http.StatusPermanentRedirect: "Pengalihan permanen",

	// 4xx Client Error
	http.StatusBadRequest:                   "Permintaan tidak valid",
	http.StatusUnauthorized:                 "Belum terotentikasi",
	http.StatusPaymentRequired:              "Pembayaran diperlukan",
	http.StatusForbidden:                    "Akses ditolak",
	http.StatusNotFound:                     "Data tidak ditemukan",
	http.StatusMethodNotAllowed:             "Metode tidak diizinkan",
	http.StatusNotAcceptable:                "Format tidak dapat diterima",
	http.StatusProxyAuthRequired:            "Autentikasi proxy diperlukan",
	http.StatusRequestTimeout:               "Waktu permintaan habis",
	http.StatusConflict:                     "Terjadi konflik data",
	http.StatusGone:                         "Sumber daya sudah tidak tersedia",
	http.StatusLengthRequired:               "Panjang konten wajib disertakan",
	http.StatusPreconditionFailed:           "Prasyarat tidak terpenuhi",
	http.StatusRequestEntityTooLarge:        "Ukuran data terlalu besar",
	http.StatusRequestURITooLong:            "URL terlalu panjang",
	http.StatusUnsupportedMediaType:         "Tipe media tidak didukung",
	http.StatusRequestedRangeNotSatisfiable: "Rentang data tidak dapat dipenuhi",
	http.StatusExpectationFailed:            "Ekspektasi tidak terpenuhi",
	http.StatusTeapot:                       "Saya adalah teko",
	http.StatusMisdirectedRequest:           "Permintaan salah arah",
	http.StatusUnprocessableEntity:          "Data tidak dapat diproses",
	http.StatusLocked:                       "Sumber daya terkunci",
	http.StatusFailedDependency:             "Gagal karena ketergantungan sebelumnya",
	http.StatusTooEarly:                     "Permintaan terlalu dini",
	http.StatusUpgradeRequired:              "Perlu peningkatan protokol",
	http.StatusPreconditionRequired:         "Prasyarat wajib disertakan",
	http.StatusTooManyRequests:              "Terlalu banyak permintaan, coba lagi nanti",
	http.StatusRequestHeaderFieldsTooLarge:  "Ukuran header terlalu besar",
	http.StatusUnavailableForLegalReasons:   "Tidak tersedia karena alasan hukum",

	// 5xx Server Error
	http.StatusInternalServerError:           "Terjadi kesalahan pada server",
	http.StatusNotImplemented:                "Fitur belum diimplementasikan",
	http.StatusBadGateway:                    "Gateway tidak valid",
	http.StatusServiceUnavailable:            "Layanan sedang tidak tersedia",
	http.StatusGatewayTimeout:                "Waktu tunggu gateway habis",
	http.StatusHTTPVersionNotSupported:       "Versi HTTP tidak didukung",
	http.StatusVariantAlsoNegotiates:         "Negosiasi varian gagal",
	http.StatusInsufficientStorage:           "Penyimpanan server tidak mencukupi",
	http.StatusLoopDetected:                  "Terdeteksi perulangan proses",
	http.StatusNotExtended:                   "Ekstensi tambahan diperlukan",
	http.StatusNetworkAuthenticationRequired: "Autentikasi jaringan diperlukan",
}

type ResponseForm struct {
	Status   int32  `json:"status"`
	Services string `json:"service"`
	Message  string `json:"pesan"`
	Payload  any    `json:"response_payload"`
}

func NewResponseForm(status int, services string, payload any) *ResponseForm {
	return &ResponseForm{
		Status:   int32(status),
		Services: services,
		Message:  pesanStatus[status],
		Payload:  payload,
	}
}
