export interface AuthSession {
  id: string | null;
  user_id: string | null;
  ip_address: string | null;
  revoked_at: string | null; 
  created_at: string | null;
}

export const authSession: AuthSession = {
  id: "01a291fe-d4e0-7c79-b64c-a54890fcff58",
  user_id: "01a2b83a-7618-77bc-91b1-8d85e38bd53d",
  ip_address: "127.0.0.1",
  revoked_at: "2026-12-20T12:54:00+07:00",
  created_at: null
};