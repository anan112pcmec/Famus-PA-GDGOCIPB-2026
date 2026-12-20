export interface ScheduledChat {
  id: string | null;
  user_id: string | null;
  target_jid: string | null;
  target_kind: string | null;
  message_text: string | null;
  scheduled_at: string | null;
  hari: string[] | null;
  last_taked_at: string | null;
  nomor: number | null;
  display_name: string | null;
  relation: string | null;
  created_at: string | null;
  updated_at: string | null;
}

export const scheduledChat: ScheduledChat = {
  id: "01a292b2-33b0-7bb6-a912-7f168140826d",
  user_id: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e",
  target_jid: "628123456789@s.whatsapp.net",
  target_kind: "CONTACT",
  message_text: "Selamat pagi",
  scheduled_at: "2026-12-20T14:00:00+07:00",
  hari: ["SENIN", "RABU"],
  last_taked_at: "2026-12-20T14:00:00+07:00",
  nomor: 1,
  display_name: "Budi",
  relation: "FRIEND",
  created_at: null,
  updated_at: null,
};