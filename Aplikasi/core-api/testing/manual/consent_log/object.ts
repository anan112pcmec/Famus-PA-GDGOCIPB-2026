export interface ConsentLog {
  id: number | null;
  user_id: string | null;
  granted: boolean | null;
  ip_address: string | null;
  changed_at: string | null;
}

export const consentLog: ConsentLog = {
  id: 9,
  user_id: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e",
  granted: false,
  ip_address: "127.0.0.1",
  changed_at: "2026-12-20T14:00:00+07:00"
};