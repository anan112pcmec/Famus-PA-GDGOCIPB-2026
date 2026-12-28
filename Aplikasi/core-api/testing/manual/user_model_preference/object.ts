export interface UserModelPreference {
  user_id: string | null;
  text_analyze: string | null;
  media_analyze: string | null;
  summarize_analyze: string | null;
  contact_analyze: string | null ; 
  respond_chat: string | null;
  updated_at: string | null;
}

export const userModelPreference: UserModelPreference = {
  user_id: "01a2b83a-7618-77bc-91b1-8d85e38bd53d",
  text_analyze: "gemma-4-31b-it",
  media_analyze: "gemini-3.5-flash-lite",
  summarize_analyze: "gemini-3.8-flash",
  contact_analyze: "gemma-3-27b-it",
  respond_chat: "gemma-4-26b-a4b-it",
  updated_at: null,
};