export interface UserPreferredChatType {
    id: number | null;
  user_id: string | null;
  chat_type:
    | "OBROLAN_CURHAT"
    | "OBROLAN_BIASA"
    | "OBROLAN_PEKERJAAN"
    | "OBROLAN_PRODUCTIVE"
    | "OBROLAN_TRANSAKSIONAL"
    | "OBROLAN_ANCAMAN"
    | "OBROLAN_SPAM" | null;
  weight: number | null;
  updated_at: string | null;
}

export const userPreferredChatType: UserPreferredChatType = {
    id: 2,
   user_id: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e",
  chat_type: "OBROLAN_TRANSAKSIONAL",
  weight: 2.8,
  updated_at: null,
};