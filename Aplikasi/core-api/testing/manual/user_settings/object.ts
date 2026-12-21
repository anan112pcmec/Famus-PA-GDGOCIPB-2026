export interface UserSetting {
  user_id: string | null;
  capture_images: boolean | null;
  capture_documents: boolean | null;
  capture_audio: boolean | null;
  capture_video: boolean | null;
  track_transactions: boolean | null;
  monitoring_type: string | null;
  reply_when_online: boolean | null;
  auto_reply_enabled: boolean | null;
  idle_persona_description: string | null;
  idle_persona_style: string | null;
  idle_persona_boundaries: string | null;
  threat_sensitivity: "LOW" | "MEDIUM" | "HIGH";
  dashboard_preferences: Record<string , unknown> | null;
  created_at: string | null; 
  updated_at: string | null;
}

export const userSetting: UserSetting = {
  user_id: "01a29953-ec22-73dd-8dd1-7e4c74644093",
  capture_images: true,
  capture_documents: false,
  capture_audio: false,
  capture_video: true,
  track_transactions: true,
  monitoring_type: null,
  reply_when_online: false,
  auto_reply_enabled: false,
  idle_persona_description: "ramah",
  idle_persona_style: "santai",
  idle_persona_boundaries: "tidak membahas uang",
  threat_sensitivity: "MEDIUM",
  dashboard_preferences: { theme: "dark" },
  updated_at: "2026-12-20T14:00:00+07:00",
  created_at: "2026-12-20T14:00:00+07:00",
};