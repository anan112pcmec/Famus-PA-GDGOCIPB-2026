export interface UserPreferredRelationType {
  id: number | null;
  user_id: string | null;
  relation_type: string | null;
  weight: number | null;
  updated_at: string | null;
}

export const userPreferredRelationType: UserPreferredRelationType = {
  id: 2,
  user_id: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e",
  relation_type: "FAMILY",
  weight: 5,
  updated_at: null,
};