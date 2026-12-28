export interface ConsentLog {
  id: number | null;
  user_id: string | null;
  granted: boolean | null;
  ip_address: string | null;
  changed_at: string | null;
}

export const consentLog: ConsentLog = {
  id: 9,
  user_id: "01a2b83a-7618-77bc-91b1-8d85e38bd53d",
  granted: false,
  ip_address: "127.0.0.1",
  changed_at: "2026-12-20T14:00:00+07:00"
};