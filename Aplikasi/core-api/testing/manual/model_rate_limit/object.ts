export interface ModelRateLimit {
  id: number | null;
  model: string | null;
  tier: string | null;
  rpm: number | null;
  rpd: number | null;
  tpm: number | null;
  updated_at: string | null;
}

export const modelRateLimit: ModelRateLimit = {
  id: 1,
  model: "gemma-3-27b-it",
  tier: "ONE",
  rpm: 100,
  rpd: 200000,
  tpm: 16000,
  updated_at: null,
};