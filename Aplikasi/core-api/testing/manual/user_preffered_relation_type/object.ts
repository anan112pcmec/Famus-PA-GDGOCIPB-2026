export interface UserPreferredRelationType {
  id: number | null;
  user_id: string | null;
  relation_type: string | null;
  weight: number | null;
  updated_at: string | null;
}

export const userPreferredRelationType: UserPreferredRelationType = {
  id: 2,
  user_id: "01a2b83a-7618-77bc-91b1-8d85e38bd53d",
  relation_type: "FAMILY",
  weight: 5,
  updated_at: null,
};