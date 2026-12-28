export interface BotSession {
  id: string | null;
  user_id: string | null;
  phone_number: string | null;
  status: "PAIRING" | "PAIRED" | "CANCELED" | "UNPAIRED";
  pairing_requested_at: string | null;
  paired_at: string | null;
  ended_at: string | null;
  created_at: string | null;
}

export const botSession: BotSession = {
  id: null,
  user_id: "01a2b83a-7618-77bc-91b1-8d85e38bd53d",
  phone_number: "081389709265",
  status: "UNPAIRED",
  pairing_requested_at: "2026-12-20T14:00:00+07:00",
  paired_at: "2026-12-20T14:00:00+07:00",
  ended_at: "2026-12-20T14:00:00+07:00",
  created_at: "2026-12-20T14:00:00+07:00",
};