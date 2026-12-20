export interface UserCustomAIPrompt {
  user_id: string | null;
  threat_level_prompt: string | null;
  chat_type_prompt: string | null;
  transaction_prompt: string | null;
  updated_at: string | null; 
}

export const userCustomAIPrompt: UserCustomAIPrompt = {
  user_id: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e",
  threat_level_prompt: "prompt ancaman",
  chat_type_prompt: "prompt jenis obrolan",
  transaction_prompt: "prompt anjay",
  updated_at: "2026-12-20T14:00:00+07:00",
};

