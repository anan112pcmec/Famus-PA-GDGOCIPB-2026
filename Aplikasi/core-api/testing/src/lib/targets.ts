import { userAICredential } from '../../manual/user_ai_credentials/object.ts';
import { rand, digits, isoIn } from './http.ts';
import type { Target } from './types.ts';

// Urutan tiap target: POST -> GET -> PATCH (pakai id dari GET) -> GET -> DELETE (pakai id dari GET).
// User induk dibuat/dihapus otomatis oleh flow.ts, jadi tinggal isi data tiap tabel.
export const TARGETS: Record<string, Target> = {
  'users': {
    path: '/users', key: ['email', 'password_hash'],
    post: () => ({
      email: `k6_${rand()}@mail.com`, password_hash: 'Bismillah_13',
      display_name: 'K6 User', phone_number: '628' + digits(9),
    }),
    find: (_, b) => ({ email: b.email }),
    patch: { display_name: 'K6 User Diubah' },
  },

  'auth-sessions': {
    path: '/auth-sessions', key: 'id',
    post: (u) => ({ user_id: u, ip_address: '127.0.0.1' }),
    patch: { revoked_at: isoIn() },
  },

  'user-ai-credentials': {
    path: '/user-ai-credentials', key: 'user_id',
    post: (u) => ({ user_id: u, gemini_api_key_enc: userAICredential.gemini_api_key_enc }),
    patch: { gemini_api_key_enc: userAICredential.gemini_api_key_enc },
    verify: [], // isinya terenkripsi, cukup pastikan record masih ada
  },

  'bot-sessions': {
    path: '/bot-sessions', key: 'id',
    post: (u) => ({ user_id: u, phone_number: '628' + digits(10), status: 'PAIRING', pairing_requested_at: isoIn() }),
    patch: { status: 'CANCELED' }, // sesi PAIRING/PAIRED tidak bisa di-delete, jadi dibatalkan dulu
  },

  'consent-logs': {
    path: '/consent-logs', key: 'id',
    post: (u) => ({ user_id: u, granted: true, changed_at: isoIn(), ip_address: '127.0.0.1' }),
    patch: { granted: false },
  },

  'user-custom-ai-prompts': {
    path: '/user-custom-ai-prompts', key: 'user_id',
    post: (u) => ({
      user_id: u, threat_level_prompt: 'prompt ancaman', chat_type_prompt: 'prompt jenis obrolan', transaction_prompt: 'prompt transaksi',
    }),
    patch: { chat_type_prompt: 'prompt jenis obrolan diubah' },
  },

  'user-settings': {
    path: '/user-settings', key: 'user_id',
    post: (u) => ({
      user_id: u, capture_images: true, capture_documents: false, capture_audio: false, capture_video: true,
      track_transactions: true, reply_when_online: false, auto_reply_enabled: false,
      idle_persona_description: 'ramah', idle_persona_style: 'santai', idle_persona_boundaries: 'tidak membahas uang',
      threat_sensitivity: 'MEDIUM', dashboard_preferences: { theme: 'dark' },
    }),
    patch: { auto_reply_enabled: true },
  },

  'user-preferred-chat-types': {
    path: '/user-preferred-chat-types', key: 'id',
    post: (u) => ({ user_id: u, chat_type: 'OBROLAN_BIASA', weight: 2.5 }),
    patch: { weight: 4.5 },
  },

  'user-preferred-relation-types': {
    path: '/user-preferred-relation-types', key: 'id',
    post: (u) => ({ user_id: u, relation_type: 'FRIEND', weight: 2.5 }),
    patch: { weight: 4.5 },
  },

  'privacy-relation-exclusions': {
    path: '/privacy-relation-exclusions', key: 'id',
    post: (u) => ({ user_id: u, relation: 'FRIEND' }),
    patch: { relation: 'FAMILY' },
  },

  'chat-entities': {
    path: '/chat-entities', key: 'id',
    post: (u) => ({
      user_id: u, wa_jid: '628' + digits(10) + '@s.whatsapp.net', kind: 'CONTACT', display_name: 'K6 Kontak',
      relation: 'FRIEND', classified_at: isoIn(), classified_by: 'PENGGUNA', nomor: '628' + digits(10), awasi: true,
    }),
    patch: { display_name: 'K6 Kontak Diubah', awasi: false },
  },

  'scheduled-chats': {
    path: '/scheduled-chats', key: 'id',
    post: (u) => ({
      user_id: u, target_jid: '628' + digits(10) + '@s.whatsapp.net', target_kind: 'CONTACT', message_text: 'Selamat pagi',
      scheduled_at: isoIn(3600 * 1000), hari: ['SENIN', 'RABU'], nomor: 1, display_name: 'K6 Target', relation: 'FRIEND',
    }),
    patch: { message_text: 'Selamat pagi diubah' },
  },

  'transactions': {
    path: '/transactions', key: 'id',
    post: (u) => ({
      user_id: u, type: 'EXPENSE', amount: 50000, currency: 'IDR', transaction_date: isoIn(),
      counterparty: 'Warung K6', description: 'makan malam', source_message_id: 'k6-' + rand(), source_media_id: null,
    }),
    patch: { amount: 75000, description: 'makan malam diubah' },
  },
};
