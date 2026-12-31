export namespace ModelsEnums {
  // ==========================================
  // relation_label
  // ==========================================
  export function relationLabelName(): string {
    return 'relation_label';
  }

  export const RelationFriend = 'FRIEND' as const;
  export const RelationFamily = 'FAMILY' as const;
  export const RelationPartner = 'PARTNER' as const;
  export const RelationWorkPartner = 'WORK_PARTNER' as const;
  export const RelationProductive = 'PRODUCTIVE' as const;
  export const RelationTransactional = 'TRANSACTIONAL' as const;
  export const RelationUnknown = 'UNKNOWN' as const;

  export const RelationLabelValues = [
    RelationFriend,
    RelationFamily,
    RelationPartner,
    RelationWorkPartner,
    RelationProductive,
    RelationTransactional,
    RelationUnknown,
  ] as const;

  export type RelationLabel = (typeof RelationLabelValues)[number];

  const relationLabelEnumsCache = new Set<string>(RelationLabelValues);

  export function relationLabelCheck(p: string): p is RelationLabel {
    return relationLabelEnumsCache.has(p);
  }

  // ==========================================
  // chat_type
  // ==========================================
  export function chatTypeName(): string {
    return 'chat_type';
  }

  export const ChatCurhat = 'OBROLAN_CURHAT' as const;
  export const ChatBiasa = 'OBROLAN_BIASA' as const;
  export const ChatPekerjaan = 'OBROLAN_PEKERJAAN' as const;
  export const ChatProductive = 'OBROLAN_PRODUCTIVE' as const;
  export const ChatTransaksional = 'OBROLAN_TRANSAKSIONAL' as const;
  export const ChatAncaman = 'OBROLAN_ANCAMAN' as const;
  export const ChatSpam = 'OBROLAN_SPAM' as const;

  export const ChatTypeValues = [
    ChatCurhat,
    ChatBiasa,
    ChatPekerjaan,
    ChatProductive,
    ChatTransaksional,
    ChatAncaman,
    ChatSpam,
  ] as const;

  export type ChatType = (typeof ChatTypeValues)[number];

  const chatTypeEnumsCache = new Set<string>(ChatTypeValues);

  export function chatTypeCheck(p: string): p is ChatType {
    return chatTypeEnumsCache.has(p);
  }

  // ==========================================
  // chat_kind
  // ==========================================
  export function chatKindName(): string {
    return 'chat_kind';
  }

  export const KindContact = 'CONTACT' as const;
  export const KindGroup = 'GROUP' as const;
  export const KindCommunity = 'COMMUNITY' as const;

  export const ChatKindValues = [KindContact, KindGroup, KindCommunity] as const;

  export type ChatKind = (typeof ChatKindValues)[number];

  const chatKindEnumsCache = new Set<string>(ChatKindValues);

  export function chatKindCheck(p: string): p is ChatKind {
    return chatKindEnumsCache.has(p);
  }

  // ==========================================
  // bot_session_status
  // ==========================================
  export function botSessionStatusName(): string {
    return 'bot_session_status';
  }

  export const BotPairing = 'PAIRING' as const;
  export const BotPaired = 'PAIRED' as const;
  export const BotCanceled = 'CANCELED' as const;
  export const BotUnpaired = 'UNPAIRED' as const;

  export const BotSessionStatusValues = [BotPairing, BotPaired, BotCanceled, BotUnpaired] as const;

  export type BotSessionStatus = (typeof BotSessionStatusValues)[number];

  const botSessionStatusEnumsCache = new Set<string>(BotSessionStatusValues);

  export function botSessionStatusCheck(p: string): p is BotSessionStatus {
    return botSessionStatusEnumsCache.has(p);
  }

  // ==========================================
  // transaction_type
  // ==========================================
  export function transactionTypeName(): string {
    return 'transaction_type';
  }

  export const Expense = 'EXPENSE' as const;
  export const Income = 'INCOME' as const;

  export const TransactionTypeValues = [Expense, Income] as const;

  export type TransactionType = (typeof TransactionTypeValues)[number];

  const transactionTypeEnumsCache = new Set<string>(TransactionTypeValues);

  export function transactionTypeCheck(p: string): p is TransactionType {
    return transactionTypeEnumsCache.has(p);
  }

  // ==========================================
  // threat_level
  // ==========================================
  export function threatLevelName(): string {
    return 'threat_level';
  }

  export const ThreatLow = 'LOW' as const;
  export const ThreatMedium = 'MEDIUM' as const;
  export const ThreatHigh = 'HIGH' as const;

  export const ThreatLevelValues = [ThreatLow, ThreatMedium, ThreatHigh] as const;

  export type ThreatLevel = (typeof ThreatLevelValues)[number];

  const threatLevelEnumsCache = new Set<string>(ThreatLevelValues);

  export function threatLevelCheck(p: string): p is ThreatLevel {
    return threatLevelEnumsCache.has(p);
  }

  // ==========================================
  // entity
  // ==========================================
  export function entityName(): string {
    return 'entity';
  }

  export const Pengguna = 'PENGGUNA' as const;
  export const AIAgent = 'AI_AGENT' as const;

  export const EntityValues = [Pengguna, AIAgent] as const;

  export type Entity = (typeof EntityValues)[number];

  const entityEnumsCache = new Set<string>(EntityValues);

  export function senderTypeCheck(p: string): p is Entity {
    return entityEnumsCache.has(p);
  }

  // ==========================================
  // nama_hari (dipakai scheduled_chats.hari / array)
  // ==========================================
  export function namaHariName(): string {
    return 'nama_hari';
  }

  export const Senin = 'SENIN' as const;
  export const Selasa = 'SELASA' as const;
  export const Rabu = 'RABU' as const;
  export const Kamis = 'KAMIS' as const;
  export const Jumat = 'JUMAT' as const;
  export const Sabtu = 'SABTU' as const;
  export const Minggu = 'MINGGU' as const;

  export const NamaHariValues = [Senin, Selasa, Rabu, Kamis, Jumat, Sabtu, Minggu] as const;

  export type NamaHari = (typeof NamaHariValues)[number];

  const hariEnumsCache = new Set<string>(NamaHariValues);

  export function hariCheck(p: string): p is NamaHari {
    return hariEnumsCache.has(p);
  }

  // ==========================================
  // urgency_level
  // ==========================================
  export function urgencyLevelName(): string {
    return 'urgency_level';
  }

  export const Urgent = 'URGENT' as const;
  export const Penting = 'PENTING' as const;
  export const BiasaSaja = 'BIASA_SAJA' as const;
  export const TidakPenting = 'TIDAK_PENTING' as const;

  export const UrgencyLevelValues = [Urgent, Penting, BiasaSaja, TidakPenting] as const;

  export type UrgencyLevel = (typeof UrgencyLevelValues)[number];

  const urgencyLevelEnumsCache = new Set<string>(UrgencyLevelValues);

  export function urgencyLevelCheck(p: string): p is UrgencyLevel {
    return urgencyLevelEnumsCache.has(p);
  }

  // ==========================================
  // media_category
  // ==========================================
  export function mediaCategoryName(): string {
    return 'media_category';
  }

  export const Image = 'IMAGE' as const;
  export const Document = 'DOCUMENT' as const;
  export const Audio = 'AUDIO' as const;
  export const Video = 'VIDEO' as const;

  export const MediaCategoryValues = [Image, Document, Audio, Video] as const;

  export type MediaCategory = (typeof MediaCategoryValues)[number];

  const mediaCategoryEnumsCache = new Set<string>(MediaCategoryValues);

  export function mediaCategoryCheck(p: string): p is MediaCategory {
    return mediaCategoryEnumsCache.has(p);
  }

  // ==========================================
  // monitoring_type
  // ==========================================
  export function monitoringTypeName(): string {
    return 'monitoring_type';
  }

  export const SafeWellMonitoring = 'SAFE_WELL_MONITORING' as const;
  export const UnsafeRealtimeMonitoring = 'UNSAFE_REALTIME_MONITORING' as const;

  export const MonitoringTypeValues = [SafeWellMonitoring, UnsafeRealtimeMonitoring] as const;

  export type MonitoringType = (typeof MonitoringTypeValues)[number];

  const monitoringTypeEnumsCache = new Set<string>(MonitoringTypeValues);

  export function monitoringTypeCheck(p: string): p is MonitoringType {
    return monitoringTypeEnumsCache.has(p);
  }

  // ==========================================
  // model
  // ==========================================
  export function modelName(): string {
    return 'model';
  }

  export const Gemma327B = 'gemma-3-27b-it' as const;
  export const GeminiTPFFlashLite = 'gemini-3.5-flash-lite' as const;
  export const GeminiTPEFlash = 'gemini-3.8-flash' as const;
  export const GeminiHelium = 'gemini-helium' as const;
  export const Gemma426BA4B = 'gemma-4-26b-a4b-it' as const;
  export const Gemma431B = 'gemma-4-31b-it' as const;
  export const Gemma4E2B = 'gemma-4-e2b-it' as const;
  export const Gemma4E4B = 'gemma-4-e4b-it' as const;
  export const Gemma412B = 'gemma-4-12b-it' as const;

  export const ModelValues = [
    Gemma327B,
    GeminiTPFFlashLite,
    GeminiTPEFlash,
    GeminiHelium,
    Gemma426BA4B,
    Gemma431B,
    Gemma4E2B,
    Gemma4E4B,
    Gemma412B,
  ] as const;

  export type Model = (typeof ModelValues)[number];

  const modelEnumsCache = new Set<string>(ModelValues);

  export function modelCheck(p: string): p is Model {
    return modelEnumsCache.has(p);
  }

  // ==========================================
  // tier_key
  // ==========================================
  export function tierKeyName(): string {
    return 'tier_key';
  }

  export const Free = 'FREE' as const;
  export const One = 'ONE' as const;
  export const Two = 'TWO' as const;
  export const Three = 'THREE' as const;

  export const TierKeyValues = [Free, One, Two, Three] as const;

  export type TierKey = (typeof TierKeyValues)[number];

  const tierKeyEnumsCache = new Set<string>(TierKeyValues);

  export function tierKeyCheck(p: string): p is TierKey {
    return tierKeyEnumsCache.has(p);
  }

  // ==========================================
  // Helper Validasi Tambahan (Array & Registry)
  // ==========================================
  export function checkArray<T extends string>(
    items: readonly string[] | undefined | null,
    checker: (val: string) => val is T,
  ): items is T[] {
    if (!Array.isArray(items)) return false;
    return items.every((item) => typeof item === 'string' && checker(item));
  }

  export const EnumRegistry = {
    [relationLabelName()]: { values: RelationLabelValues, check: relationLabelCheck },
    [chatTypeName()]: { values: ChatTypeValues, check: chatTypeCheck },
    [chatKindName()]: { values: ChatKindValues, check: chatKindCheck },
    [botSessionStatusName()]: { values: BotSessionStatusValues, check: botSessionStatusCheck },
    [transactionTypeName()]: { values: TransactionTypeValues, check: transactionTypeCheck },
    [threatLevelName()]: { values: ThreatLevelValues, check: threatLevelCheck },
    [entityName()]: { values: EntityValues, check: senderTypeCheck },
    [namaHariName()]: { values: NamaHariValues, check: hariCheck },
    [urgencyLevelName()]: { values: UrgencyLevelValues, check: urgencyLevelCheck },
    [mediaCategoryName()]: { values: MediaCategoryValues, check: mediaCategoryCheck },
    [monitoringTypeName()]: { values: MonitoringTypeValues, check: monitoringTypeCheck },
    [modelName()]: { values: ModelValues, check: modelCheck },
    [tierKeyName()]: { values: TierKeyValues, check: tierKeyCheck },
  } as const;
}
