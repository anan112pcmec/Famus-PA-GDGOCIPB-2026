export interface MessageMedia {
  media_id: string | null;
  object_key: string | null;
  category: "IMAGE" | "DOCUMENT" | "AUDIO" | "VIDEO" | null;
  extension: string | null;
  mime_type: string | null;
  size_bytes: number | null;
  original_filename: string | null;
}

export interface Message {
  id: string | null;
  user_id: string | null;
  session_id: string | null;
  chat_entities_id: string | null;
  wa_message_id: string | null;
  chat_jid: string | null;
  chat_name: string | null;
  sender_jid: string | null;
  sender_name: string | null;
  nomor: string | null;
  is_from_me: boolean | null;
  is_bot_reply: boolean | null;
  productive_reason: string | null;
  edited_at: string | null;
  text: string | null;
  kind: "CONTACT" | "GROUP" | "COMMUNITY" | null;
  relation: string | null;
  chat_type: string | null;
  urgency: "URGENT" | "PENTING" | "BIASA_SAJA" | "TIDAK_PENTING" | null;
  has_media: boolean | null;
  media: MessageMedia[] | null;
  transaction_id: string | null;
  seen: boolean | null;
  created_at: string | null;
}

export const message: Message = {
  id: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e_3EB0C767D26A1B2C4D5E_", 
  user_id: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e",
  session_id: "01a292b2-33b0-7bb6-a912-7f168140826d",
  chat_entities_id: "01a2929e-ea9c-7ef3-910a-4abed4ad8e1c",
  wa_message_id: "3EB0C767D26A1B2C4D5E",
  chat_jid: "628123456789@s.whatsapp.net",
  chat_name: "SIPA",
  sender_jid: "628123456789@s.whatsapp.net",
  sender_name: "PELER",
  nomor: "628123456789",
  is_from_me: false,
  is_bot_reply: false,
  productive_reason: null,
  edited_at: null,
  text: "Halo, lagi apa?",
  kind: "CONTACT",
  relation: "FRIEND",
  chat_type: "OBROLAN_BIASA",
  urgency: "BIASA_SAJA",
  has_media: true,
  media: [
    {
      media_id: "01a292be-8080-7d4d-aa4a-3bf7896a9465",
      object_key: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e/01a292be-8080-7d4d-aa4a-3bf7896a9465.jpg",
      category: "IMAGE",
      extension: "jpg",
      mime_type: "image/jpeg",
      size_bytes: 20480,
      original_filename: "foto.jpg",
    },
  ],
  transaction_id: null,
  seen: false,
  created_at: "1766214000",
};