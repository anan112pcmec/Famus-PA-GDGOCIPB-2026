import { Request } from '#lib/request/standard.ts';

export namespace MsModels {
  export type MessageMediaData = {
    media_id: string | null;
    object_key: string | null;
    category: string | null;
    extension: string | null;
    mime_type: string | null;
    size_bytes: number | null;
    original_filename: string | null;
  };

  export class MessageMedia {
    media_id = $state<string | null>(null);
    object_key = $state<string | null>(null);
    category = $state<string | null>(null);
    extension = $state<string | null>(null);
    mime_type = $state<string | null>(null);
    size_bytes = $state<number | null>(null);
    original_filename = $state<string | null>(null);

    constructor(init?: Partial<MessageMediaData> | null) {
      this.Assign(init);
    }

    static ToPlain = (init?: Partial<MessageMediaData> | null): MessageMediaData => ({
      media_id: init?.media_id === undefined ? null : init.media_id,
      object_key: init?.object_key === undefined ? null : init.object_key,
      category: init?.category === undefined ? null : init.category,
      extension: init?.extension === undefined ? null : init.extension,
      mime_type: init?.mime_type === undefined ? null : init.mime_type,
      size_bytes: init?.size_bytes === undefined ? null : init.size_bytes,
      original_filename: init?.original_filename === undefined ? null : init.original_filename,
    });

    public Assign(init?: Partial<MessageMediaData> | null): void {
      this.media_id = init?.media_id === undefined ? null : init.media_id;
      this.object_key = init?.object_key === undefined ? null : init.object_key;
      this.category = init?.category === undefined ? null : init.category;
      this.extension = init?.extension === undefined ? null : init.extension;
      this.mime_type = init?.mime_type === undefined ? null : init.mime_type;
      this.size_bytes = init?.size_bytes === undefined ? null : init.size_bytes;
      this.original_filename =
        init?.original_filename === undefined ? null : init.original_filename;
    }

    public toJSON(): MessageMediaData {
      return MessageMedia.ToPlain(this);
    }
  }

  export type MessageData = {
    id: string | null;
    user_id: string | null;
    session_id: string | null;
    chat_entities_id: string | null;
    wa_message_id: string | null;
    chat_jid: string | null;
    chat_name: string | null;
    sender_jid: string | null;
    sender_name: string | null;
    nomor: string | null;
    is_from_me: boolean | null;
    is_bot_reply: boolean | null;
    productive_reason: string | null;
    edited_at: string | null;
    text: string | null;
    kind: string | null;
    relation: string | null;
    chat_type: string | null;
    urgency: string | null;
    has_media: boolean | null;
    media: MessageMediaData[] | null;
    transaction_id: string | null;
    seen: boolean | null;
    created_at: string | null;
  };

  export class Message {
    id = $state<string | null>(null);
    user_id = $state<string | null>(null);
    session_id = $state<string | null>(null);
    chat_entities_id = $state<string | null>(null);
    wa_message_id = $state<string | null>(null);
    chat_jid = $state<string | null>(null);
    chat_name = $state<string | null>(null);
    sender_jid = $state<string | null>(null);
    sender_name = $state<string | null>(null);
    nomor = $state<string | null>(null);
    is_from_me = $state<boolean | null>(null);
    is_bot_reply = $state<boolean | null>(null);
    productive_reason = $state<string | null>(null);
    edited_at = $state<string | null>(null);
    text = $state<string | null>(null);
    kind = $state<string | null>(null);
    relation = $state<string | null>(null);
    chat_type = $state<string | null>(null);
    urgency = $state<string | null>(null);
    has_media = $state<boolean | null>(null);
    media = $state<MessageMedia[] | null>(null);
    transaction_id = $state<string | null>(null);
    seen = $state<boolean | null>(null);
    created_at = $state<string | null>(null);

    constructor(init?: Partial<MessageData> | null) {
      this.Assign(init);
    }

    static ToPlain = (init?: Partial<MessageData> | null): MessageData => ({
      id: init?.id === undefined ? null : init.id,
      user_id: init?.user_id === undefined ? null : init.user_id,
      session_id: init?.session_id === undefined ? null : init.session_id,
      chat_entities_id: init?.chat_entities_id === undefined ? null : init.chat_entities_id,
      wa_message_id: init?.wa_message_id === undefined ? null : init.wa_message_id,
      chat_jid: init?.chat_jid === undefined ? null : init.chat_jid,
      chat_name: init?.chat_name === undefined ? null : init.chat_name,
      sender_jid: init?.sender_jid === undefined ? null : init.sender_jid,
      sender_name: init?.sender_name === undefined ? null : init.sender_name,
      nomor: init?.nomor === undefined ? null : init.nomor,
      is_from_me: init?.is_from_me === undefined ? null : init.is_from_me,
      is_bot_reply: init?.is_bot_reply === undefined ? null : init.is_bot_reply,
      productive_reason: init?.productive_reason === undefined ? null : init.productive_reason,
      edited_at: init?.edited_at === undefined ? null : init.edited_at,
      text: init?.text === undefined ? null : init.text,
      kind: init?.kind === undefined ? null : init.kind,
      relation: init?.relation === undefined ? null : init.relation,
      chat_type: init?.chat_type === undefined ? null : init.chat_type,
      urgency: init?.urgency === undefined ? null : init.urgency,
      has_media: init?.has_media === undefined ? null : init.has_media,
      media:
        init?.media === undefined || init.media === null
          ? null
          : init.media.map((item) => MessageMedia.ToPlain(item)),
      transaction_id: init?.transaction_id === undefined ? null : init.transaction_id,
      seen: init?.seen === undefined ? null : init.seen,
      created_at: init?.created_at === undefined ? null : init.created_at,
    });

    public Assign(init?: Partial<MessageData> | null): void {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.session_id = init?.session_id === undefined ? null : init.session_id;
      this.chat_entities_id = init?.chat_entities_id === undefined ? null : init.chat_entities_id;
      this.wa_message_id = init?.wa_message_id === undefined ? null : init.wa_message_id;
      this.chat_jid = init?.chat_jid === undefined ? null : init.chat_jid;
      this.chat_name = init?.chat_name === undefined ? null : init.chat_name;
      this.sender_jid = init?.sender_jid === undefined ? null : init.sender_jid;
      this.sender_name = init?.sender_name === undefined ? null : init.sender_name;
      this.nomor = init?.nomor === undefined ? null : init.nomor;
      this.is_from_me = init?.is_from_me === undefined ? null : init.is_from_me;
      this.is_bot_reply = init?.is_bot_reply === undefined ? null : init.is_bot_reply;
      this.productive_reason =
        init?.productive_reason === undefined ? null : init.productive_reason;
      this.edited_at = init?.edited_at === undefined ? null : init.edited_at;
      this.text = init?.text === undefined ? null : init.text;
      this.kind = init?.kind === undefined ? null : init.kind;
      this.relation = init?.relation === undefined ? null : init.relation;
      this.chat_type = init?.chat_type === undefined ? null : init.chat_type;
      this.urgency = init?.urgency === undefined ? null : init.urgency;
      this.has_media = init?.has_media === undefined ? null : init.has_media;
      this.media =
        init?.media === undefined || init.media === null
          ? null
          : init.media.map((item) => new MessageMedia(item));
      this.transaction_id = init?.transaction_id === undefined ? null : init.transaction_id;
      this.seen = init?.seen === undefined ? null : init.seen;
      this.created_at = init?.created_at === undefined ? null : init.created_at;
    }

    public toJSON(): MessageData {
      return Message.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'index/messages';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<MessageData>(
        'GET',
        Request.BuildUrl('/' + Message.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: MessageData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<MessageData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: MessageData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<MessageData>(
        'GET',
        Request.BuildUrl('/' + Message.CoreApiEndpointName()),
        Message.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => Message.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + Message.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + Message.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + Message.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }
}
