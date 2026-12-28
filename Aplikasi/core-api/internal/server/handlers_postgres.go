package server

// Handler 60 endpoint PostgreSQL (15 tabel x 4 CRUD).

import (
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"Murot-pa/core-api/helper"
	"Murot-pa/core-api/internal/response"
	pg_models "Murot-pa/core-api/internal/storage/postgres/models"
)

// POST /api/v1/users
// Error: 400 parameter_tidak_valid, 409 email_atau_nomor_sudah_dipakai

// Ini Contoh Format Create Buat lu
func (s *Server) createUser(c *fiber.Ctx) error {
	const services string = "CreateUser" // Wajib ada nama Services sesuai nama function dan CamelCase kalau lu perhatiin nama function nya kan createUser maka services nya CreateUser

	var data pg_models.Users
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)                                                        // Wajib membuat Log
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil)) // wajib mereturn dengan betuk begini
	}

	fmt.Println("Data User: ", data) // Wajib log data setelah dapat

	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated { //  Wajib Panggil method dari data sesuai konteks function nya kan kalau lu liat nama function nya createUser ya berarti panggil method Create
		fmt.Println("Gagal memasukan data user ke dalam table user")

	}

	return Response(c, response.NewResponseForm(status, services, nil)) // Perhatikan Ini create jadi tidak akan mereturn data apapun

}

// GET /api/v1/users
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getUser(c *fiber.Ctx) error {
	const services string = "GetUser" //  Wajib ada nama services nya sesuai nama function dan CamelCase kalau lu perhatiin disininama function nya kan getUser maka nama servicesnya berarti GetUser

	// Ini semua wildcard nya lu gaperlu nulis ulang lagi semua udh gw sediain jangan diutak atik
	// Lihat untuk ID di table mana pun wajib di sanitasi dulu karna tipe datanya uuid.UUID

	// Selain Id dan
	var data pg_models.Users = pg_models.Users{
		ID:           helper.ParseUUIDOrNil(c.Query("id")),
		Email:        helper.StringOrNil(c.Query("email")),         // Jika kosong harus nil
		PasswordHash: helper.StringOrNil(c.Query("password_hash")), // Jika kosong harus nil
		DisplayName:  helper.StringOrNil(c.Query("display_name")),  // Jika kosong harus nil
		PhoneNumber:  helper.StringOrNil(c.Query("phone_number")),  // Jika kosong harus nil
		CreatedAt:    helper.TimestampOrNil(c.Query("created_at")), // Jika kosong harus nil
		UpdatedAt:    helper.TimestampOrNil(c.Query("updated_at")), // Jika kosong harus nil
	}

	fmt.Println("Data User: ", data) //  wajib print datanya

	var email, passwordHash, displayName, phoneNumber, createdAt, updatedAt any
	if data.Email != nil {
		email = *data.Email
	}
	if data.PasswordHash != nil {
		passwordHash = *data.PasswordHash
	}
	if data.DisplayName != nil {
		displayName = *data.DisplayName
	}
	if data.PhoneNumber != nil {
		phoneNumber = *data.PhoneNumber
	}
	if data.CreatedAt != nil {
		createdAt = *data.CreatedAt
	}
	if data.UpdatedAt != nil {
		updatedAt = *data.UpdatedAt
	}

	fmt.Println(
		"Data User:",
		data.ID,
		email,
		passwordHash,
		displayName,
		phoneNumber,
		createdAt,
		updatedAt,
	)

	limit := c.QueryInt("limit", 0) // Jika kosong harus nol

	fmt.Println("Limit: ", limit) // wajib print limitnya

	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data user") // wajib melakukan print

	}

	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/users
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 409 email_atau_nomor_sudah_dipakai, 502 bot_gagal_sinkron (jika nomor berubah)
func (s *Server) updateUser(c *fiber.Ctx) error {
	const services string = "UpdateUser" //  Wajib ada nama services nya sesuai nama function dan CamelCase kalau lu perhatiin disininama function nya kan UpdateUser maka nama servicesnya berarti UpdateUser
	var data pg_models.Users
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)                                                        // Wajib membuat Log
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil)) // wajib mereturn dengan betuk begini
	}

	fmt.Println("Data User: ", data) // Wajib log data setelah dapat

	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK { //  Wajib Panggil method dari data sesuai konteks function nya kan kalau lu liat nama function nya UpdateUser ya berarti panggil method Update
		fmt.Println("Gagal update data user ke dalam table user")
	} else {
		go s.patchUsersCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/users
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteUser(c *fiber.Ctx) error {
	const services string = "DeleteUser" //  Wajib ada nama services nya sesuai nama function dan CamelCase kalau lu perhatiin disininama function nya kan deleteUser maka nama servicesnya berarti DeleteUser
	var data pg_models.Users
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)                                                        // Wajib membuat Log
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil)) // wajib mereturn dengan betuk begini
	}

	fmt.Println("Data User: ", data) // Wajib log data setelah dapat

	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK { //  Wajib Panggil method dari data sesuai konteks function nya kan kalau lu liat nama function nya DeleteUser ya berarti panggil method Delete
		fmt.Println("Gagal delete data user ke dalam table user")
	} else {
		go s.deleteUsersCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}

// POST /api/v1/auth-sessions
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan
func (s *Server) createAuthSession(c *fiber.Ctx) error {
	const services string = "CreateAuthSession"
	var data pg_models.AuthSession
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data AuthSession: ", data)
	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated {
		fmt.Println("Gagal memasukan data auth session ke dalam table auth_sessions")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/auth-sessions
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getAuthSession(c *fiber.Ctx) error {
	const services string = "GetAuthSession"
	if invalidUUIDQuery(c, "id", "user_id") {
		fmt.Println("Query uuid tidak valid")
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	data := pg_models.AuthSession{
		ID:        helper.ParseUUIDOrNil(c.Query("id")),
		UserID:    helper.ParseUUIDOrNil(c.Query("user_id")),
		IPAddress: helper.StringOrNil(c.Query("ip_address")),
		RevokedAt: helper.TimestampOrNil(c.Query("revoked_at")),
		CreatedAt: helper.TimestampOrNil(c.Query("created_at")),
	}
	fmt.Println("Data AuthSession: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data auth session")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/auth-sessions
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 409 sesi_sudah_dicabut
func (s *Server) updateAuthSession(c *fiber.Ctx) error {
	const services string = "UpdateAuthSession"
	var data pg_models.AuthSession
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data AuthSession: ", data)
	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal update data auth session ke dalam table auth_sessions")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/auth-sessions
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteAuthSession(c *fiber.Ctx) error {
	const services string = "DeleteAuthSession"
	var data pg_models.AuthSession
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data AuthSession: ", data)
	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data auth session ke dalam table auth_sessions")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// POST /api/v1/user-ai-credentials
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 key_sudah_ada
func (s *Server) createUserAICredential(c *fiber.Ctx) error {
	const services string = "CreateUserAICredential"
	var data pg_models.UserAICredential
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserAICredential: ", data)
	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated {
		fmt.Println("Gagal memasukan data user ai credential ke dalam table user_ai_credentials")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/user-ai-credentials
// Error: 400 parameter_tidak_valid, 403 akses_ditolak (rahasia tidak boleh dibuka), 404 data_tidak_ditemukan
func (s *Server) getUserAICredential(c *fiber.Ctx) error {
	const services string = "GetUserAICredential"
	if invalidUUIDQuery(c, "user_id") {
		fmt.Println("Query uuid tidak valid")
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	data := pg_models.UserAICredential{
		UserID:          helper.ParseUUIDOrNil(c.Query("user_id")),
		GeminiAPIKeyEnc: helper.ParseByteaPtrOrNil(c.Query("gemini_api_key_enc")),
		Tier:            helper.StringOrNil(c.Query("tier")),
		UpdatedAt:       helper.TimestampOrNil(c.Query("updated_at")),
	}
	fmt.Println("Data UserAICredential: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data user ai credential")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/user-ai-credentials
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 422 key_ditolak_bot (tidak valid / gagal dekripsi), 502 bot_gagal_sinkron
func (s *Server) updateUserAICredential(c *fiber.Ctx) error {
	const services string = "UpdateUserAICredential"
	var data pg_models.UserAICredential
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserAICredential: ", data)
	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal update data user ai credential ke dalam table user_ai_credentials")
	} else {
		go s.patchUserAICredentialCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/user-ai-credentials
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteUserAICredential(c *fiber.Ctx) error {
	const services string = "DeleteUserAICredential"
	var data pg_models.UserAICredential
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserAICredential: ", data)
	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data user ai credential ke dalam table user_ai_credentials")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// POST /api/v1/bot-sessions
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 sesi_aktif_sudah_ada (PAIRING/PAIRED)
func (s *Server) createBotSession(c *fiber.Ctx) error {
	const services string = "CreateBotSession"
	var data pg_models.BotSession
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data BotSession: ", data)
	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated {
		fmt.Println("Gagal memasukan data bot session ke dalam table bot_sessions")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/bot-sessions
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getBotSession(c *fiber.Ctx) error {
	const services string = "GetBotSession"
	data := pg_models.BotSession{
		ID:                 helper.ParseUUIDOrNil(c.Query("id")),
		UserID:             helper.ParseUUIDOrNil(c.Query("user_id")),
		PhoneNumber:        helper.StringOrNil(c.Query("phone_number")),
		Status:             helper.StringOrNil(c.Query("status")),
		PairingRequestedAt: helper.TimestampOrNil(c.Query("pairing_requested_at")),
		PairedAt:           helper.TimestampOrNil(c.Query("paired_at")),
		EndedAt:            helper.TimestampOrNil(c.Query("ended_at")),
		CreatedAt:          helper.TimestampOrNil(c.Query("created_at")),
	}
	fmt.Println("Data BotSession: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data bot session")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/bot-sessions
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 409 perpindahan_status_tidak_valid
func (s *Server) updateBotSession(c *fiber.Ctx) error {
	const services string = "UpdateBotSession"
	var data pg_models.BotSession
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data BotSession: ", data)
	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal update data bot session ke dalam table bot_sessions")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/bot-sessions
// Error: 404 data_tidak_ditemukan, 409 sesi_masih_aktif (unpair dulu)
func (s *Server) deleteBotSession(c *fiber.Ctx) error {
	const services string = "DeleteBotSession"
	var data pg_models.BotSession
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data BotSession: ", data)
	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data bot session ke dalam table bot_sessions")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// POST /api/v1/consent-logs
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan
func (s *Server) createConsentLog(c *fiber.Ctx) error {
	const services string = "CreateConsentLog"
	var data pg_models.ConsentLog
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data ConsentLog: ", data)
	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated {
		fmt.Println("Gagal memasukan data consent log ke dalam table consent_logs")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/consent-logs
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getConsentLog(c *fiber.Ctx) error {
	const services string = "GetConsentLog"
	if invalidUUIDQuery(c, "user_id") {
		fmt.Println("Query uuid tidak valid")
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	grantedRaw := c.Query("granted")
	if grantedRaw == "" {
		grantedRaw = c.Query("grated")
	}
	data := pg_models.ConsentLog{
		ID:        helper.NumberOrNil[int64](int64(c.QueryInt("id", 0))),
		UserID:    helper.ParseUUIDOrNil(c.Query("user_id")),
		Granted:   helper.BoolOrNil(grantedRaw),
		ChangedAt: helper.TimestampOrNil(c.Query("changed_at")),
		IPAddress: helper.StringOrNil(c.Query("ip_address")),
	}
	fmt.Println("Data ConsentLog: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data consent log")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/consent-logs
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) updateConsentLog(c *fiber.Ctx) error {
	const services string = "UpdateConsentLog"
	var data pg_models.ConsentLog
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data ConsentLog: ", data)
	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal update data consent log ke dalam table consent_logs")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/consent-logs
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteConsentLog(c *fiber.Ctx) error {
	const services string = "DeleteConsentLog"
	var data pg_models.ConsentLog
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data ConsentLog: ", data)
	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data consent log ke dalam table consent_logs")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// POST /api/v1/user-custom-ai-prompts
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 prompt_sudah_ada
func (s *Server) createUserCustomAIPrompt(c *fiber.Ctx) error {
	const services string = "CreateUserCustomAIPrompt"
	var data pg_models.UserConstraintPrompt
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserConstraintPrompt: ", data)
	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated {
		fmt.Println("Gagal memasukan data user constraint prompt ke dalam table users_constraint_prompt")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/user-custom-ai-prompts
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getUserCustomAIPrompt(c *fiber.Ctx) error {
	const services string = "GetUserCustomAIPrompt"
	if invalidUUIDQuery(c, "user_id") {
		fmt.Println("Query uuid tidak valid")
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	txPromptRaw := c.Query("transaction_prompt")
	if txPromptRaw == "" {
		txPromptRaw = c.Query("transaction_type_prompt")
	}
	data := pg_models.UserConstraintPrompt{
		UserID:            helper.ParseUUIDOrNil(c.Query("user_id")),
		ThreatLevelPrompt: helper.StringOrNil(c.Query("threat_level_prompt")),
		ChatTypePrompt:    helper.StringOrNil(c.Query("chat_type_prompt")),
		TransactionPrompt: helper.StringOrNil(txPromptRaw),
		UpdatedAt:         helper.TimestampOrNil(c.Query("updated_at")),
	}
	fmt.Println("Data UserConstraintPrompt: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data user constraint prompt")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/user-custom-ai-prompts
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) updateUserCustomAIPrompt(c *fiber.Ctx) error {
	const services string = "UpdateUserCustomAIPrompt"
	var data pg_models.UserConstraintPrompt
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserConstraintPrompt: ", data)
	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal update data user constraint prompt ke dalam table users_constraint_prompt")
	} else {
		go s.patchUserConstraintPromptCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/user-custom-ai-prompts
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteUserCustomAIPrompt(c *fiber.Ctx) error {
	const services string = "DeleteUserCustomAIPrompt"
	var data pg_models.UserConstraintPrompt
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserConstraintPrompt: ", data)
	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data user constraint prompt ke dalam table users_constraint_prompt")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// POST /api/v1/user-settings
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 pengaturan_sudah_ada
func (s *Server) createUserSetting(c *fiber.Ctx) error {
	const services string = "CreateUserSetting"
	var data pg_models.UserSettings
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserSettings: ", data)
	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated {
		fmt.Println("Gagal memasukan data user settings ke dalam table user_settings")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/user-settings
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getUserSetting(c *fiber.Ctx) error {
	const services string = "GetUserSetting"
	if invalidUUIDQuery(c, "user_id") {
		fmt.Println("Query uuid tidak valid")
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	data := pg_models.UserSettings{
		UserID:                 helper.ParseUUIDOrNil(c.Query("user_id")),
		CaptureImages:          helper.BoolOrNil(c.Query("capture_images")),
		CaptureDocuments:       helper.BoolOrNil(c.Query("capture_documents")),
		CaptureAudio:           helper.BoolOrNil(c.Query("capture_audio")),
		CaptureVideo:           helper.BoolOrNil(c.Query("capture_video")),
		TrackTransactions:      helper.BoolOrNil(c.Query("track_transactions")),
		MonitoringType:         helper.StringOrNil(c.Query("monitoring_type")),
		ReplyWhenOnline:        helper.BoolOrNil(c.Query("reply_when_online")),
		AutoReplyEnabled:       helper.BoolOrNil(c.Query("auto_reply_enabled")),
		IdlePersonaDescription: helper.StringOrNil(c.Query("idle_persona_description")),
		IdlePersonaStyle:       helper.StringOrNil(c.Query("idle_persona_style")),
		IdlePersonaBoundaries:  helper.StringOrNil(c.Query("idle_persona_boundaries")),
		ThreatSensitivity:      helper.StringOrNil(c.Query("threat_sensitivity")),
		DashboardPreferences:   helper.ParseJSONOrNil(c.Query("dashboard_preferences")),
		CreatedAt:              helper.TimestampOrNil(c.Query("created_at")),
		UpdatedAt:              helper.TimestampOrNil(c.Query("updated_at")),
	}
	fmt.Println("Data UserSettings: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data user settings")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/user-settings
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) updateUserSetting(c *fiber.Ctx) error {
	const services string = "UpdateUserSetting"
	var data pg_models.UserSettings
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserSettings: ", data)
	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal update data user settings ke dalam table user_settings")
	} else {
		go s.patchUserSettingCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/user-settings
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteUserSetting(c *fiber.Ctx) error {
	const services string = "DeleteUserSetting"
	var data pg_models.UserSettings
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserSettings: ", data)
	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data user settings ke dalam table user_settings")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// POST /api/v1/user-preferred-chat-types
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 preferensi_sudah_ada
func (s *Server) createUserPreferredChatType(c *fiber.Ctx) error {
	const services string = "CreateUserPreferredChatType"
	var data pg_models.UserPreferredChatType
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserPreferredChatType: ", data)
	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated {
		fmt.Println("Gagal memasukan data user preferred chat type ke dalam table user_preferred_chat_types")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/user-preferred-chat-types
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getUserPreferredChatType(c *fiber.Ctx) error {
	const services string = "GetUserPreferredChatType"

	data := pg_models.UserPreferredChatType{
		ID:        helper.NumberOrNil(int64(c.QueryInt("id", 0))),
		UserID:    helper.ParseUUIDOrNil(c.Query("user_id")),
		ChatType:  helper.StringOrNil(c.Query("chat_type")),
		Weight:    helper.ParseFloat64PtrOrNil(c.Query("weight")),
		UpdatedAt: helper.TimestampOrNil(c.Query("updated_at")),
	}
	fmt.Println("Data UserPreferredChatType: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data user preferred chat type")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/user-preferred-chat-types/{chat_type}
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) updateUserPreferredChatType(c *fiber.Ctx) error {
	const services string = "UpdateUserPreferredChatType"
	var data pg_models.UserPreferredChatType
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserPreferredChatType: ", data)
	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal update data user preferred chat type ke dalam table user_preferred_chat_types")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/user-preferred-chat-types/{chat_type}
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteUserPreferredChatType(c *fiber.Ctx) error {
	const services string = "DeleteUserPreferredChatType"
	var data pg_models.UserPreferredChatType
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserPreferredChatType: ", data)
	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data user preferred chat type ke dalam table user_preferred_chat_types")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// POST /api/v1/user-preferred-relation-types
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 preferensi_sudah_ada
func (s *Server) createUserPreferredRelationType(c *fiber.Ctx) error {
	const services string = "CreateUserPreferredRelationType"
	var data pg_models.UserPreferredRelationType
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserPreferredRelationType: ", data)
	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated {
		fmt.Println("Gagal memasukan data user preferred relation type ke dalam table users_preferred_relation_types")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/user-preferred-relation-types
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getUserPreferredRelationType(c *fiber.Ctx) error {
	const services string = "GetUserPreferredRelationType"

	data := pg_models.UserPreferredRelationType{
		ID:           helper.NumberOrNil(int64(c.QueryInt("id", 0))),
		UserID:       helper.ParseUUIDOrNil(c.Query("user_id")),
		RelationType: helper.StringOrNil(c.Query("relation_type")),
		Weight:       helper.ParseFloat64PtrOrNil(c.Query("weight")),
		UpdatedAt:    helper.TimestampOrNil(c.Query("updated_at")),
	}
	fmt.Println("Data UserPreferredRelationType: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data user preferred relation type")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/user-preferred-relation-types
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) updateUserPreferredRelationType(c *fiber.Ctx) error {
	const services string = "UpdateUserPreferredRelationType"
	var data pg_models.UserPreferredRelationType
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserPreferredRelationType: ", data)
	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal update data user preferred relation type ke dalam table users_preferred_relation_types")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/user-preferred-relation-types
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteUserPreferredRelationType(c *fiber.Ctx) error {
	const services string = "DeleteUserPreferredRelationType"
	var data pg_models.UserPreferredRelationType
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserPreferredRelationType: ", data)
	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data user preferred relation type ke dalam table users_preferred_relation_types")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// POST /api/v1/privacy-relation-exclusions
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 pengecualian_sudah_ada, 502 bot_gagal_sinkron
func (s *Server) createPrivacyRelationExclusion(c *fiber.Ctx) error {
	const services string = "CreatePrivacyRelationExclusion"
	var data pg_models.PrivacyRelationExclusion
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data PrivacyRelationExclusion: ", data)
	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated {
		fmt.Println("Gagal memasukan data privacy relation exclusion ke dalam table privacy_relation_exclusions")
	} else {
		go s.putPrivacyRelationExclusionCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/privacy-relation-exclusions
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getPrivacyRelationExclusion(c *fiber.Ctx) error {
	const services string = "GetPrivacyRelationExclusion"

	data := pg_models.PrivacyRelationExclusion{
		ID:        helper.NumberOrNil[int64](int64(c.QueryInt("id", 0))),
		UserID:    helper.ParseUUIDOrNil(c.Query("user_id")),
		Relation:  helper.StringOrNil(c.Query("relation_label")),
		CreatedAt: helper.TimestampOrNil(c.Query("created_at")),
	}
	fmt.Println("Data PrivacyRelationExclusion: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data privacy relation exclusion")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/privacy-relation-exclusions
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) updatePrivacyRelationExclusion(c *fiber.Ctx) error {
	const services string = "UpdatePrivacyRelationExclusion"
	var data pg_models.PrivacyRelationExclusion
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data PrivacyRelationExclusion: ", data)
	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal update data privacy relation exclusion ke dalam table privacy_relation_exclusions")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/privacy-relation-exclusions
// Error: 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) deletePrivacyRelationExclusion(c *fiber.Ctx) error {
	const services string = "DeletePrivacyRelationExclusion"
	var data pg_models.PrivacyRelationExclusion
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data PrivacyRelationExclusion: ", data)
	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data privacy relation exclusion ke dalam table privacy_relation_exclusions")
	} else {
		go s.deletePrivacyRelationExclusionCBA(&data)
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// POST /api/v1/chat-entities
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 wa_jid_sudah_ada, 502 bot_gagal_sinkron
func (s *Server) createChatEntity(c *fiber.Ctx) error {
	const services string = "CreateChatEntity"
	var data pg_models.ChatEntities
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data ChatEntities: ", data)
	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated {
		fmt.Println("Gagal memasukan data chat entity ke dalam table chat_entities")
	} else {
		go s.putChatEntitiesCBA(&data)
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/chat-entities
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getChatEntity(c *fiber.Ctx) error {
	const services string = "GetChatEntity"

	data := pg_models.ChatEntities{
		ID:           helper.ParseUUIDOrNil(c.Query("id")),
		UserID:       helper.ParseUUIDOrNil(c.Query("user_id")),
		WaJid:        helper.StringOrNil(c.Query("wa_jid")),
		Kind:         helper.StringOrNil(c.Query("kind")),
		DisplayName:  helper.StringOrNil(c.Query("display_name")),
		Relation:     helper.StringOrNil(c.Query("relation")),
		ClassifiedAt: helper.TimestampOrNil(c.Query("classified_at")),
		ClassifiedBy: helper.StringOrNil(c.Query("classified_by")),
		Nomor:        helper.StringOrNil(c.Query("nomor")),
		Awasi:        helper.BoolOrNil(c.Query("awasi")),
		CreatedAt:    helper.TimestampOrNil(c.Query("created_at")),
		UpdatedAt:    helper.TimestampOrNil(c.Query("updated_at")),
	}
	fmt.Println("Data ChatEntities: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data chat entity")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/chat-entities
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) updateChatEntity(c *fiber.Ctx) error {
	const services string = "UpdateChatEntity"
	var data pg_models.ChatEntities
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data ChatEntities: ", data)
	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal update data chat entity ke dalam table chat_entities")
	} else {
		go s.patchChatEntitiesCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/chat-entities
// Error: 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) deleteChatEntity(c *fiber.Ctx) error {
	const services string = "DeleteChatEntity"
	var data pg_models.ChatEntities
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data ChatEntities: ", data)
	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data chat entity ke dalam table chat_entities")
	} else {
		go s.deleteChatEntitiesCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}

// POST /api/v1/scheduled-chats
// Error: 400 parameter_tidak_valid (waktu/hari/pesan salah), 404 user_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) createScheduledChat(c *fiber.Ctx) error {
	const services string = "CreateScheduledChat"
	var data pg_models.ScheduledChat
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data ScheduledChat: ", data)
	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated {
		fmt.Println("Gagal memasukan data scheduled chat ke dalam table scheduled_chats")
	} else {
		go s.putScheduledChatsCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/scheduled-chats
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getScheduledChat(c *fiber.Ctx) error {
	const services string = "GetScheduledChat"

	data := pg_models.ScheduledChat{
		ID:          helper.ParseUUIDOrNil(c.Query("id")),
		UserID:      helper.ParseUUIDOrNil(c.Query("user_id")),
		TargetJID:   helper.StringOrNil(c.Query("target_jid")),
		TargetKind:  helper.StringOrNil(c.Query("target_kind")),
		MessageText: helper.StringOrNil(c.Query("message_text")),
		ScheduledAt: helper.TimestampOrNil(c.Query("scheduled_at")),
		Hari:        helper.ParseStringArrayOrNil(c.Query("hari")),
		LastTakedAt: helper.TimestampOrNil(c.Query("last_taked_at")),
		Nomor:       helper.ParseIntPtrOrNil(c.Query("nomor")),
		DisplayName: helper.StringOrNil(c.Query("display_name")),
		Relation:    helper.StringOrNil(c.Query("relation")),
		CreatedAt:   helper.TimestampOrNil(c.Query("created_at")),
		UpdatedAt:   helper.TimestampOrNil(c.Query("updated_at")),
	}
	fmt.Println("Data ScheduledChat: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data scheduled chat")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/scheduled-chats
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) updateScheduledChat(c *fiber.Ctx) error {
	const services string = "UpdateScheduledChat"
	var data pg_models.ScheduledChat
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data ScheduledChat: ", data)
	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal update data scheduled chat ke dalam table scheduled_chats")
	} else {
		go s.patchScheduledChatsCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/scheduled-chats
// Error: 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) deleteScheduledChat(c *fiber.Ctx) error {
	const services string = "DeleteScheduledChat"
	var data pg_models.ScheduledChat
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data ScheduledChat: ", data)
	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data scheduled chat ke dalam table scheduled_chats")
	} else {
		go s.deleteScheduledChatsCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}

// POST /api/v1/transactions
// Error: 400 parameter_tidak_valid (nominal/jenis salah), 404 user_tidak_ditemukan, 409 transaksi_sudah_tercatat
func (s *Server) createTransaction(c *fiber.Ctx) error {
	const services string = "CreateTransaction"
	var data pg_models.Transaction
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data Transaction: ", data)
	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated {
		fmt.Println("Gagal memasukan data transaction ke dalam table transactions")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/transactions
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getTransaction(c *fiber.Ctx) error {
	const services string = "GetTransaction"

	var amount float64
	if parsedAmt := helper.ParseFloat64PtrOrNil(c.Query("amount")); parsedAmt != nil {
		amount = *parsedAmt
	}
	data := pg_models.Transaction{
		ID:              helper.ParseUUIDOrNil(c.Query("id")),
		UserID:          helper.ParseUUIDOrNil(c.Query("user_id")),
		Type:            helper.StringOrNil(c.Query("type")),
		Amount:          amount,
		Currency:        helper.StringOrNil(c.Query("currency")),
		TransactionDate: helper.TimestampOrNil(c.Query("transaction_date")),
		Counterparty:    helper.StringOrNil(c.Query("counterparty")),
		Description:     helper.StringOrNil(c.Query("description")),
		SourceMessageID: helper.StringOrNil(c.Query("source_message_id")),
		SourceMediaID:   parseUUIDPtr(c.Query("source_media_id")),
		CreatedAt:       helper.TimestampOrNil(c.Query("created_at")),
		UpdatedAt:       helper.TimestampOrNil(c.Query("updated_at")),
	}
	fmt.Println("Data Transaction: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data transaction")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/transactions
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) updateTransaction(c *fiber.Ctx) error {
	const services string = "UpdateTransaction"
	var data pg_models.Transaction
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data Transaction: ", data)
	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal update data transaction ke dalam table transactions")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/transactions
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteTransaction(c *fiber.Ctx) error {
	const services string = "DeleteTransaction"
	var data pg_models.Transaction
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data Transaction: ", data)
	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data transaction ke dalam table transactions")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// POST /api/v1/user-models-preference
// Error: 400 parameter_tidak_valid (nominal/jenis salah), 404 user_tidak_ditemukan, 409 user_model_preference_sudah_tercatat
func (s *Server) createUserModelPreference(c *fiber.Ctx) error {
	const services string = "CreateUserModelPreference"
	var data pg_models.UserModelPreference
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserModelPreference: ", data)
	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated {
		fmt.Println("Gagal memasukan data user model preference ke dalam table user_model_preference")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/user-model-preference
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getUserModelPreference(c *fiber.Ctx) error {
	const services string = "GetUserModelPreference"

	data := pg_models.UserModelPreference{
		UserID:           helper.ParseUUIDOrNil(c.Query("user_id")),
		TextAnalyze:      helper.StringOrNil(c.Query("text_analyze")),
		MediaAnalyze:     helper.StringOrNil(c.Query("media_analyze")),
		SummarizeAnalyze: helper.StringOrNil(c.Query("summarize_analyze")),
		RespondChat:      helper.StringOrNil(c.Query("respond_chat")),
		ContactAnalyze:   helper.StringOrNil(c.Query("contact_analyze")),
		UpdatedAt:        helper.TimestampOrNil(c.Query("updated_at")),
	}
	fmt.Println("Data Transaction: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data transaction")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/user-model-preference
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) updateUserModelPreference(c *fiber.Ctx) error {
	const services string = "UpdateUserModelPreference"
	var data pg_models.UserModelPreference
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserModelPreference: ", data)
	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal update data user model preference ke dalam table user_model_preference")
	} else {
		go s.patchUserModelPreferenceCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/user-model-preference
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteUserModelPreference(c *fiber.Ctx) error {
	const services string = "DeleteUserModelPreference"
	var data pg_models.UserModelPreference
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data UserModelPreference: ", data)
	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data user model preference ke dalam table user_model_preference")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// POST /api/v1/model_rate_limit
// Error: 400 parameter_tidak_valid (nominal/jenis salah), 404 data_tidak_ditemukan, 409 model_rate_limit_sudah_tercatat
func (s *Server) createModelRateLimit(c *fiber.Ctx) error {
	const services string = "CreateModelRateLimit"
	var data pg_models.ModelRateLimit
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data ModelRateLimit: ", data)
	status := data.Create(c.Context(), s.conn.PG)
	if status != http.StatusCreated {
		fmt.Println("Gagal memasukan data model rate limit ke dalam table model_rate_limit")
	} else {
		go s.putModelRateLimitCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/model_rate_limit
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getModelRateLimit(c *fiber.Ctx) error {
	const services string = "GetModelRateLimit"

	data := pg_models.ModelRateLimit{
		ID:        helper.NumberOrNil(int64(c.QueryInt("id"))),
		Model:     helper.StringOrNil(c.Query("model")),
		Tier:      helper.StringOrNil(c.Query("tier")),
		Rpm:       helper.NumberOrNil(int64(c.QueryInt("rpm"))),
		Rpd:       helper.NumberOrNil(int64(c.QueryInt("rpd"))),
		Tpm:       helper.NumberOrNil(int64(c.QueryInt("tpm"))),
		ITpm:      helper.NumberOrNil(int64(c.QueryInt("itpm"))),
		RTpm:      helper.NumberOrNil(int64(c.QueryInt("rtpm"))),
		UpdatedAt: helper.TimestampOrNil(c.Query("updated_at")),
	}
	fmt.Println("Data ModelRateLimit: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.PG, limit)
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data model rate limit")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/model_rate_limit
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) updateModelRateLimit(c *fiber.Ctx) error {
	const services string = "UpdateModelRateLimit"
	var data pg_models.ModelRateLimit
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data ModelRateLimit: ", data)
	status := data.Update(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal update data model rate limit ke dalam table model_rate_limit")
	} else {
		go s.patchModelRateLimitCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/model_rate_limit
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteModelRateLimit(c *fiber.Ctx) error {
	const services string = "DeleteModelRateLimit"
	var data pg_models.ModelRateLimit
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data ModelRateLimit: ", data)
	status := data.Delete(c.Context(), s.conn.PG)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data model rate limit ke dalam table model_rate_limit")
	} else {
		go s.deleteModelRateLimitCBA(&data)
	}

	return Response(c, response.NewResponseForm(status, services, nil))
}
