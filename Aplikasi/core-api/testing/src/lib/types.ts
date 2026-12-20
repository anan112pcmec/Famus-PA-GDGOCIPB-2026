export type Json = Record<string, unknown>;

export interface Target {
  path: string;                                   // path setelah /api/v1
  key: 'id' | 'user_id' | ['email' | 'password_hash', 'email' | 'password_hash'];                          // "id" kalau tabelnya punya id, kalau tidak user_id (PK-nya)
  post: (userId: string) => Json;                 // body POST
  find?: (userId: string, body: Json) => Json;    // query GET (default: user_id)
  patch: Json;                                    // field yang diubah
  verify?: string[];                              // field yang dicek setelah PATCH (default: semua field patch)
}
