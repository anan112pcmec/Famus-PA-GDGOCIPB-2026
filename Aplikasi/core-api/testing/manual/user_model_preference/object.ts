export interface UserModelPreference {
  user_id: string | null;
  text_analyze: string | null;
  media_analyze: string | null;
  summarize_analyze: string | null;
  respond_chat: string | null;
  updated_at: string | null;
}

export const userModelPreference: UserModelPreference = {
  user_id: "01a29953-ec22-73dd-8dd1-7e4c74644093",
  text_analyze: "gemma-3-27b-it",
  media_analyze: "gemini-3.5-flash-lite",
  summarize_analyze: "gemini-3.8-flash",
  respond_chat: "gemma-4-26b-a4b-it",
  updated_at: null,
};