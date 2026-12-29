package models_enums

func RelationLabelName() string {
	return "relation_label"
}

const (
	RelationFriend        string = "FRIEND"
	RelationFamily        string = "FAMILY"
	RelationPartner       string = "PARTNER"
	RelationWorkPartner   string = "WORK_PARTNER"
	RelationProductive    string = "PRODUCTIVE"
	RelationTransactional string = "TRANSACTIONAL"
	RelationUnknown       string = "UNKNOWN"
)

var RelationLabelEnumsCache map[string]bool = map[string]bool{
	RelationFriend:        true,
	RelationFamily:        true,
	RelationPartner:       true,
	RelationWorkPartner:   true,
	RelationProductive:    true,
	RelationTransactional: true,
	RelationUnknown:       true,
}

func RelationLabelCheck(p string) bool {
	return RelationLabelEnumsCache[p]
}

func ChatTypeName() string {
	return "chat_type"
}

const (
	ChatCurhat        string = "OBROLAN_CURHAT"
	ChatBiasa         string = "OBROLAN_BIASA"
	ChatPekerjaan     string = "OBROLAN_PEKERJAAN"
	ChatProductive    string = "OBROLAN_PRODUCTIVE"
	ChatTransaksional string = "OBROLAN_TRANSAKSIONAL"
	ChatAncaman       string = "OBROLAN_ANCAMAN"
	ChatSpam          string = "OBROLAN_SPAM"
)

var ChatTypeEnumsCache map[string]bool = map[string]bool{
	ChatCurhat:        true,
	ChatBiasa:         true,
	ChatPekerjaan:     true,
	ChatProductive:    true,
	ChatTransaksional: true,
	ChatAncaman:       true,
	ChatSpam:          true,
}

func ChatTypeCheck(p string) bool {
	return ChatTypeEnumsCache[p]
}

func ChatKindName() string {
	return "chat_kind"
}

const (
	KindContact   string = "CONTACT"
	KindGroup     string = "GROUP"
	KindCommunity string = "COMMUNITY"
)

var chatKindEnumsCache map[string]bool = map[string]bool{
	KindContact:   true,
	KindGroup:     true,
	KindCommunity: true,
}

func ChatKindCheck(p string) bool {
	return chatKindEnumsCache[p]
}

func BotSessionStatusName() string {
	return "bot_session_status"
}

const (
	BotPairing  string = "PAIRING"
	BotPaired   string = "PAIRED"
	BotCanceled string = "CANCELED"
	BotUnpaired string = "UNPAIRED"
)

var botSessionStatusEnumsCache map[string]bool = map[string]bool{
	BotPairing:  true,
	BotPaired:   true,
	BotCanceled: true,
	BotUnpaired: true,
}

func BotSessionStatusCheck(p string) bool {
	return botSessionStatusEnumsCache[p]
}

func TransactionTypeName() string {
	return "transaction_type"
}

const (
	Expense string = "EXPENSE"
	Income  string = "INCOME"
)

var transactionTypeEnumsCache map[string]bool = map[string]bool{
	Expense: true,
	Income:  true,
}

func TransactionTypeCheck(p string) bool {
	return transactionTypeEnumsCache[p]
}

func ThreatLevelName() string {
	return "threat_level"
}

const (
	ThreatLow    string = "LOW"
	ThreatMedium string = "MEDIUM"
	ThreatHigh   string = "HIGH"
)

var threatLevelEnumsCache map[string]bool = map[string]bool{
	ThreatLow:    true,
	ThreatMedium: true,
	ThreatHigh:   true,
}

func ThreatLevelCheck(p string) bool {
	return threatLevelEnumsCache[p]
}

func EntityName() string {
	return "entity"
}

const (
	Pengguna string = "PENGGUNA"
	AIAgent  string = "AI_AGENT"
)

var entityEnumsCache map[string]bool = map[string]bool{
	Pengguna: true,
	AIAgent:  true,
}

func SenderTypeCheck(p string) bool {
	return entityEnumsCache[p]
}

// string dipakai scheduled_chats.hari (array).

func NamaHariName() string {
	return "nama_hari"
}

const (
	Senin  string = "SENIN"
	Selasa string = "SELASA"
	Rabu   string = "RABU"
	Kamis  string = "KAMIS"
	Jumat  string = "JUMAT"
	Sabtu  string = "SABTU"
	Minggu string = "MINGGU"
)

var hariEnumsCache map[string]bool = map[string]bool{
	Senin:  true,
	Selasa: true,
	Rabu:   true,
	Kamis:  true,
	Jumat:  true,
	Sabtu:  true,
	Minggu: true,
}

func HariCheck(p string) bool {
	return hariEnumsCache[p]
}

func UrgencyLevelName() string {
	return "urgency_level"
}

const (
	Urgent       string = "URGENT"
	Penting      string = "PENTING"
	BiasaSaja    string = "BIASA_SAJA"
	TidakPenting string = "TIDAK_PENTING"
)

var UrgencyLevelEnumsCache map[string]bool = map[string]bool{
	Urgent:       true,
	Penting:      true,
	BiasaSaja:    true,
	TidakPenting: true,
}

func UrgencyLevelCheck(p string) bool {
	return UrgencyLevelEnumsCache[p]
}

const (
	Image    string = "IMAGE"
	Document string = "DOCUMENT"
	Audio    string = "AUDIO"
	Video    string = "VIDEO"
)

func MediaCategoryName() string {
	return "media_category"
}

var mediaCategoryEnumsCache map[string]bool = map[string]bool{
	Image:    true,
	Document: true,
	Audio:    true,
	Video:    true,
}

func MediaCategoryCheck(p string) bool {
	return mediaCategoryEnumsCache[p]
}

func MonitoringTypeName() string {
	return "monitoring_type"
}

const (
	SafeWellMonitoring       string = "SAFE_WELL_MONITORING"
	UnsafeRealtimeMonitoring string = "UNSAFE_REALTIME_MONITORING"
)

var monitoringTypeEnumsCache map[string]bool = map[string]bool{
	SafeWellMonitoring:       true,
	UnsafeRealtimeMonitoring: true,
}

func MonitoringTypeCheck(p string) bool {
	return monitoringTypeEnumsCache[p]
}

func ModelName() string {
	return "model"
}

const (
	Gemma327B          string = "gemma-3-27b-it"
	GeminiTPFFlashLite string = "gemini-3.5-flash-lite"
	GeminiTPEFlash     string = "gemini-3.8-flash"
	GeminiHelium       string = "gemini-helium"
	Gemma426BA4B       string = "gemma-4-26b-a4b-it"
	Gemma431B          string = "gemma-4-31b-it"
	Gemma4E2B          string = "gemma-4-e2b-it"
	Gemma4E4B          string = "gemma-4-e4b-it"
	Gemma412B          string = "gemma-4-12b-it"
)

var ModelEnumsCache map[string]bool = map[string]bool{
	Gemma327B:          true,
	GeminiTPFFlashLite: true,
	GeminiTPEFlash:     true,
	GeminiHelium:       true,
	Gemma426BA4B:       true,
	Gemma431B:          true,
	Gemma4E2B:          true,
	Gemma4E4B:          true,
	Gemma412B:          true,
}

func ModelCheck(p string) bool {
	return ModelEnumsCache[p]
}

func TierKeyName() string {
	return "tier_key"
}

const (
	Free  string = "FREE"
	One   string = "ONE"
	Two   string = "TWO"
	Three string = "THREE"
)

var tierKeyEnumsCache map[string]bool = map[string]bool{
	Free:  true,
	One:   true,
	Two:   true,
	Three: true,
}

func TierKeyCheck(p string) bool {
	return tierKeyEnumsCache[p]
}
