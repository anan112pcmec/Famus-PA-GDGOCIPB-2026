import { Request } from '#lib/request/standard.ts';

export namespace MsModels {
  export class MessageMedia {
    media_id!: string | null;
    object_key!: string | null;
    category!: string | null;
    extension!: string | null;
    mime_type!: string | null;
    size_bytes!: number | null;
    original_filename!: string | null;

    constructor(init?: Partial<MessageMedia> | null) {
      this.media_id = init?.media_id === undefined ? null : init.media_id;
      this.object_key = init?.object_key === undefined ? null : init.object_key;
      this.category = init?.category === undefined ? null : init.category;
      this.extension = init?.extension === undefined ? null : init.extension;
      this.mime_type = init?.mime_type === undefined ? null : init.mime_type;
      this.size_bytes = init?.size_bytes === undefined ? null : init.size_bytes;
      this.original_filename =
        init?.original_filename === undefined ? null : init.original_filename;
    }
  }

  export class Message {
    id!: string | null;
    user_id!: string | null;
    session_id!: string | null;
    chat_entities_id!: string | null;
    wa_message_id!: string | null;
    chat_jid!: string | null;
    chat_name!: string | null;
    sender_jid!: string | null;
    sender_name!: string | null;
    nomor!: string | null;
    is_from_me!: boolean | null;
    is_bot_reply!: boolean | null;
    productive_reason!: string | null;
    edited_at!: string | null;
    text!: string | null;
    kind!: string | null;
    relation!: string | null;
    chat_type!: string | null;
    urgency!: string | null;
    has_media!: boolean | null;
    media!: MessageMedia[] | null;
    transaction_id!: string | null;
    seen!: boolean | null;
    created_at!: string | null;

    constructor(init?: Partial<Message> | null) {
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
      this.media = init?.media === undefined ? null : init.media;
      this.transaction_id = init?.transaction_id === undefined ? null : init.transaction_id;
      this.seen = init?.seen === undefined ? null : init.seen;
      this.created_at = init?.created_at === undefined ? null : init.created_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'index/messages';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: Message[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<Message>(
        'GET',
        Request.BuildUrl('/' + Message.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new Message(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + Message.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + Message.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + Message.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }
}
