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
  user_id: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e",
  phone_number: "081389709265",
  status: "UNPAIRED",
  pairing_requested_at: "2026-12-20T14:00:00+07:00",
  paired_at: "2026-12-20T14:00:00+07:00",
  ended_at: "2026-12-20T14:00:00+07:00",
  created_at: "2026-12-20T14:00:00+07:00",
};