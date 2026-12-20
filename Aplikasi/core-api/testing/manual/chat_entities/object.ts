export interface ChatEntity {
  id: string | null;
  user_id: string | null;
  wa_jid: string | null;
  kind: string | null;
  display_name: string | null;
  relation: string | null;
  classified_at: string | null;
  classified_by: string | null;
  nomor: string | null;
  awasi: boolean | null;
  created_at: string | null;
  updated_at: string | null;
}

export const chatEntity: ChatEntity = {
  id: "01a2929e-ea9c-7ef3-910a-4abed4ad8e1c",
  user_id: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e",
  wa_jid: "628123456789@s.whatsapp.net",
  kind: "CONTACT",
  display_name: "SIPA",
  relation: "FRIEND",
  classified_at: "2026-12-20T14:00:00+07:00",
  classified_by: "PENGGUNA",
  nomor: "628123456789",
  awasi: true,
  created_at: null,
  updated_at: null,
};