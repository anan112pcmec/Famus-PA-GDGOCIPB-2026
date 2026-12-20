export interface Users {
  id: string | null;
  email: string | null;
  password_hash: string | null;
  display_name: string | null ;
  phone_number: string | null;
}

export const users: Users = {
  id: "01a291f2-d21c-7f07-85c2-7d02be169f62",
  email: "budi@mail.com",
  password_hash: null,
  display_name: null,
  phone_number: "628123456789",
};