export interface Media {
  user_id: string | null;
  category: "IMAGE" | "DOCUMENT" | "AUDIO" | "VIDEO" | null;
  message_id: string | null;
  extension: string | null;
  presigned_url: string | null;
  media_url: string | null;
}

export const media: Media = {
  user_id: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e",
  category: "AUDIO",
  message_id: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e_3EB0C767D26A1B2C4D5E_",
  extension: ".mp3",
  presigned_url: null,
  media_url: null,
};

export const mediaBaru: Media = {
   user_id: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e",
  category: "AUDIO",
  message_id: "01a291e6-81a3-74ca-ae3d-58b1685c1f7e_3EB0C767D26A1B2C4D5E_",
  extension: ".mp3",
  presigned_url: null,
  media_url: null,
};

// Ambil satu field dari body respon ({data:{...}} atau langsung {...})
export function field(body: unknown, name: string): string | null {
  try {
    const j = JSON.parse(String(body));
    const d = j.data ?? j;
    return d[name] ?? null;
  } catch (e) {
    return null;
  }
}