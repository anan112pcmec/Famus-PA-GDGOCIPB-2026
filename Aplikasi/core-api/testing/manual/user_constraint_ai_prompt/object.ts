export interface UserCustomAIPrompt {
  user_id: string | null;
  threat_level_prompt: string | null;
  chat_type_prompt: string | null;
  transaction_prompt: string | null;
  updated_at: string | null; 
}

export const userCustomAIPrompt: UserCustomAIPrompt = {
  user_id: "01a2b83a-7618-77bc-91b1-8d85e38bd53d",
  threat_level_prompt: "prompt ancaman",
  chat_type_prompt: "prompt jenis obrolan",
  transaction_prompt: "prompt anjay",
  updated_at: "2026-12-20T14:00:00+07:00",
};

