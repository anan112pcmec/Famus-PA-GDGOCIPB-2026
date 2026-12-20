export interface Transaction {
  id: string | null;
  user_id: string | null;
  type: string | null;
  amount: number | null;
  currency: string | null;
  transaction_date: string | null;
  counterparty: string | null;
  description: string | null;
  source_message_id: string | null;
  source_media_id: string | null;
  created_at: string | null;
  updated_at: string | null;
}

export const transaction: Transaction = {
  id: "01a292be-8080-7d4d-aa4a-3bf7896a9465",
  user_id: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e",
  type: "EXPENSE",
  amount: 50000,
  currency: "IDR",
  transaction_date: "2026-12-20T14:00:00+07:00",
  counterparty: "Warung Budi",
  description: "makan malem",
  source_message_id: "92ff2fef-f2efed-3eded2-eve3ce",
  source_media_id: null,
  created_at: null,
  updated_at: null,
};