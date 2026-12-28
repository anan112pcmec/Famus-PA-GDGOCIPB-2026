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
   user_id: "01a2b83a-7618-77bc-91b1-8d85e38bd53d",
  chat_type: "OBROLAN_TRANSAKSIONAL",
  weight: 2.8,
  updated_at: null,
};