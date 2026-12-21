export interface Users {
  id: string | null;
  email: string | null;
  password_hash: string | null;
  display_name: string | null ;
  phone_number: string | null;
}

export const users: Users = {
  id: "01a29953-ec22-73dd-8dd1-7e4c74644093",
  email: "budi@mail.com",
  password_hash: "Sibudi12",
  display_name: "Budi nih",
  phone_number: "628123456789",
};