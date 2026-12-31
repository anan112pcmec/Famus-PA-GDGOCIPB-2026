import { Helper } from '#lib/helper/helper.sever.ts';
import { Request } from '#lib/request/standard.ts';

export namespace PgModels {
  export class Users {
    public id!: string | null;
    email!: string | null;
    password_hash!: string | null;
    display_name!: string | null;
    phone_number!: string | null;
    created_at!: Date | string | null;
    updated_at!: Date | string | null;

    constructor(init?: Partial<Users> | null) {
      this.id = init?.id === undefined ? null : init.id;
      this.email = init?.email === undefined ? null : init.email;
      this.password_hash = init?.password_hash === undefined ? null : init.password_hash;
      this.display_name = init?.display_name === undefined ? null : init.display_name;
      this.phone_number = init?.phone_number === undefined ? null : init.phone_number;
      this.created_at = init?.created_at === undefined ? null : init.created_at;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'users';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: Users[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<Users>(
        'GET',
        Request.BuildUrl('/' + Users.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new Users(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      if (this.id === null || this.id.trim() === '') {
        this.id = Helper.GenerateUUID();
      }
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + Users.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + Users.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + Users.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }

  export class AuthSession {
    id!: string | null;
    user_id!: string | null;
    ip_address!: string | null;
    revoked_at!: Date | string | null;
    created_at!: Date | string | null;

    constructor(init?: Partial<AuthSession> | null) {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.ip_address = init?.ip_address === undefined ? null : init.ip_address;
      this.revoked_at = init?.revoked_at === undefined ? null : init.revoked_at;
      this.created_at = init?.created_at === undefined ? null : init.created_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'auth-session';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: AuthSession[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<AuthSession>(
        'GET',
        Request.BuildUrl('/' + AuthSession.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new AuthSession(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      if (this.id === null || this.id.trim() === '') {
        this.id = Helper.GenerateUUID();
      }
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + AuthSession.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + AuthSession.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + AuthSession.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }

  export class UserAICredential {
    user_id!: string | null;
    gemini_api_key_enc!: Uint8Array | string | null;
    tier!: string | null;
    updated_at!: Date | string | null;

    constructor(init?: Partial<UserAICredential> | null) {
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.gemini_api_key_enc =
        init?.gemini_api_key_enc === undefined ? null : init.gemini_api_key_enc;
      this.tier = init?.tier === undefined ? null : init.tier;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'user-ai-credentials';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: UserAICredential[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<UserAICredential>(
        'GET',
        Request.BuildUrl('/' + UserAICredential.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new UserAICredential(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + UserAICredential.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + UserAICredential.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + UserAICredential.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }

  export class BotSession {
    id!: string | null;
    user_id!: string | null;
    phone_number!: string | null;
    status!: string | null;
    pairing_requested_at!: Date | string | null;
    paired_at!: Date | string | null;
    ended_at!: Date | string | null;
    created_at!: Date | string | null;

    constructor(init?: Partial<BotSession> | null) {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.phone_number = init?.phone_number === undefined ? null : init.phone_number;
      this.status = init?.status === undefined ? null : init.status;
      this.pairing_requested_at =
        init?.pairing_requested_at === undefined ? null : init.pairing_requested_at;
      this.paired_at = init?.paired_at === undefined ? null : init.paired_at;
      this.ended_at = init?.ended_at === undefined ? null : init.ended_at;
      this.created_at = init?.created_at === undefined ? null : init.created_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'bot-sessions';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: BotSession[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<BotSession>(
        'GET',
        Request.BuildUrl('/' + BotSession.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new BotSession(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      if (this.id === null || this.id.trim() === '') {
        this.id = Helper.GenerateUUID();
      }
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + BotSession.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + BotSession.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + BotSession.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }

  export class ConsentLog {
    id!: number | null;
    user_id!: string | null;
    granted!: boolean | null;
    changed_at!: Date | string | null;
    ip_address!: string | null;

    constructor(init?: Partial<ConsentLog> | null) {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.granted = init?.granted === undefined ? null : init.granted;
      this.changed_at = init?.changed_at === undefined ? null : init.changed_at;
      this.ip_address = init?.ip_address === undefined ? null : init.ip_address;
    }

    static CoreApiEndpointName = (): string => {
      return 'consent-logs';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: ConsentLog[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<ConsentLog>(
        'GET',
        Request.BuildUrl('/' + ConsentLog.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new ConsentLog(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + ConsentLog.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + ConsentLog.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + ConsentLog.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }

  export class UserConstraintPrompt {
    user_id!: string | null;
    threat_level_prompt!: string | null;
    chat_type_prompt!: string | null;
    transaction_prompt!: string | null;
    updated_at!: Date | string | null;

    constructor(init?: Partial<UserConstraintPrompt> | null) {
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.threat_level_prompt =
        init?.threat_level_prompt === undefined ? null : init.threat_level_prompt;
      this.chat_type_prompt = init?.chat_type_prompt === undefined ? null : init.chat_type_prompt;
      this.transaction_prompt =
        init?.transaction_prompt === undefined ? null : init.transaction_prompt;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'user-custom-ai-prompts';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: UserConstraintPrompt[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<UserConstraintPrompt>(
        'GET',
        Request.BuildUrl('/' + UserConstraintPrompt.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new UserConstraintPrompt(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + UserConstraintPrompt.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + UserConstraintPrompt.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + UserConstraintPrompt.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }

  export class UserSettings {
    user_id!: string | null;
    capture_images!: boolean | null;
    capture_documents!: boolean | null;
    capture_audio!: boolean | null;
    capture_video!: boolean | null;
    track_transactions!: boolean | null;
    monitoring_type!: string | null;
    reply_when_online!: boolean | null;
    auto_reply_enabled!: boolean | null;
    idle_persona_description!: string | null;
    idle_persona_style!: string | null;
    idle_persona_boundaries!: string | null;
    threat_sensitivity!: string | null;
    dashboard_preferences!: Record<string, unknown> | null;
    created_at!: Date | string | null;
    updated_at!: Date | string | null;

    constructor(init?: Partial<UserSettings> | null) {
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.capture_images = init?.capture_images === undefined ? null : init.capture_images;
      this.capture_documents =
        init?.capture_documents === undefined ? null : init.capture_documents;
      this.capture_audio = init?.capture_audio === undefined ? null : init.capture_audio;
      this.capture_video = init?.capture_video === undefined ? null : init.capture_video;
      this.track_transactions =
        init?.track_transactions === undefined ? null : init.track_transactions;
      this.monitoring_type = init?.monitoring_type === undefined ? null : init.monitoring_type;
      this.reply_when_online =
        init?.reply_when_online === undefined ? null : init.reply_when_online;
      this.auto_reply_enabled =
        init?.auto_reply_enabled === undefined ? null : init.auto_reply_enabled;
      this.idle_persona_description =
        init?.idle_persona_description === undefined ? null : init.idle_persona_description;
      this.idle_persona_style =
        init?.idle_persona_style === undefined ? null : init.idle_persona_style;
      this.idle_persona_boundaries =
        init?.idle_persona_boundaries === undefined ? null : init.idle_persona_boundaries;
      this.threat_sensitivity =
        init?.threat_sensitivity === undefined ? null : init.threat_sensitivity;
      this.dashboard_preferences =
        init?.dashboard_preferences === undefined ? null : init.dashboard_preferences;
      this.created_at = init?.created_at === undefined ? null : init.created_at;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'user-settings';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: UserSettings[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<UserSettings>(
        'GET',
        Request.BuildUrl('/' + UserSettings.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new UserSettings(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + UserSettings.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + UserSettings.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + UserSettings.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }

  export class UserPreferredChatType {
    id!: number | null;
    user_id!: string | null;
    chat_type!: string | null;
    weight!: number | null;
    updated_at!: Date | string | null;

    constructor(init?: Partial<UserPreferredChatType> | null) {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.chat_type = init?.chat_type === undefined ? null : init.chat_type;
      this.weight = init?.weight === undefined ? null : init.weight;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'user-preferred-chat-types';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: UserPreferredChatType[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<UserPreferredChatType>(
        'GET',
        Request.BuildUrl('/' + UserPreferredChatType.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new UserPreferredChatType(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + UserPreferredChatType.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + UserPreferredChatType.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + UserPreferredChatType.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }

  export class UserPreferredRelationType {
    id!: number | null;
    user_id!: string | null;
    relation_type!: string | null;
    weight!: number | null;
    updated_at!: Date | string | null;

    constructor(init?: Partial<UserPreferredRelationType> | null) {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.relation_type = init?.relation_type === undefined ? null : init.relation_type;
      this.weight = init?.weight === undefined ? null : init.weight;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'user-preferred-chat-types';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: UserPreferredRelationType[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<UserPreferredRelationType>(
        'GET',
        Request.BuildUrl('/' + UserPreferredRelationType.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new UserPreferredRelationType(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + UserPreferredRelationType.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + UserPreferredRelationType.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + UserPreferredRelationType.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }

  export class PrivacyRelationExclusion {
    id!: number | null;
    user_id!: string | null;
    relation!: string | null;
    created_at!: Date | string | null;

    constructor(init?: Partial<PrivacyRelationExclusion> | null) {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.relation = init?.relation === undefined ? null : init.relation;
      this.created_at = init?.created_at === undefined ? null : init.created_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'privacy-relation-exclusions';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: PrivacyRelationExclusion[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<PrivacyRelationExclusion>(
        'GET',
        Request.BuildUrl('/' + PrivacyRelationExclusion.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new PrivacyRelationExclusion(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + PrivacyRelationExclusion.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + PrivacyRelationExclusion.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + PrivacyRelationExclusion.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }

  export class ChatEntities {
    id!: string | null;
    user_id!: string | null;
    wa_jid!: string | null;
    kind!: string | null;
    display_name!: string | null;
    relation!: string | null;
    classified_at!: Date | string | null;
    classified_by!: string | null;
    nomor!: string | null;
    awasi!: boolean | null;
    created_at!: Date | string | null;
    updated_at!: Date | string | null;

    constructor(init?: Partial<ChatEntities> | null) {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.wa_jid = init?.wa_jid === undefined ? null : init.wa_jid;
      this.kind = init?.kind === undefined ? null : init.kind;
      this.display_name = init?.display_name === undefined ? null : init.display_name;
      this.relation = init?.relation === undefined ? null : init.relation;
      this.classified_at = init?.classified_at === undefined ? null : init.classified_at;
      this.classified_by = init?.classified_by === undefined ? null : init.classified_by;
      this.nomor = init?.nomor === undefined ? null : init.nomor;
      this.awasi = init?.awasi === undefined ? null : init.awasi;
      this.created_at = init?.created_at === undefined ? null : init.created_at;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'chat-entities';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: ChatEntities[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<ChatEntities>(
        'GET',
        Request.BuildUrl('/' + ChatEntities.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new ChatEntities(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      if (this.id === null || this.id.trim() === '') {
        this.id = Helper.GenerateUUID();
      }
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + ChatEntities.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + ChatEntities.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + ChatEntities.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }

  export class ScheduledChat {
    id!: string | null;
    user_id!: string | null;
    target_jid!: string | null;
    target_kind!: string | null;
    message_text!: string | null;
    scheduled_at!: Date | string | null;
    hari!: string[] | null;
    last_taked_at!: Date | string | null;
    nomor!: number | null;
    display_name!: string | null;
    relation!: string | null;
    created_at!: Date | string | null;
    updated_at!: Date | string | null;

    constructor(init?: Partial<ScheduledChat> | null) {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.target_jid = init?.target_jid === undefined ? null : init.target_jid;
      this.target_kind = init?.target_kind === undefined ? null : init.target_kind;
      this.message_text = init?.message_text === undefined ? null : init.message_text;
      this.scheduled_at = init?.scheduled_at === undefined ? null : init.scheduled_at;
      this.hari = init?.hari === undefined ? null : init.hari;
      this.last_taked_at = init?.last_taked_at === undefined ? null : init.last_taked_at;
      this.nomor = init?.nomor === undefined ? null : init.nomor;
      this.display_name = init?.display_name === undefined ? null : init.display_name;
      this.relation = init?.relation === undefined ? null : init.relation;
      this.created_at = init?.created_at === undefined ? null : init.created_at;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'scheduled-chats';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: ScheduledChat[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<ScheduledChat>(
        'GET',
        Request.BuildUrl('/' + ScheduledChat.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new ScheduledChat(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      if (this.id === null || this.id.trim() === '') {
        this.id = Helper.GenerateUUID();
      }
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + ScheduledChat.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + ScheduledChat.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + ScheduledChat.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }

  export class Transaction {
    id!: string | null;
    user_id!: string | null;
    type!: string | null;
    amount!: number | null;
    currency!: string | null;
    transaction_date!: Date | string | null;
    counterparty!: string | null;
    description!: string | null;
    source_message_id!: string | null;
    source_media_id!: string | null;
    created_at!: Date | string | null;
    updated_at!: Date | string | null;

    constructor(init?: Partial<Transaction> | null) {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.type = init?.type === undefined ? null : init.type;
      this.amount = init?.amount === undefined ? null : init.amount;
      this.currency = init?.currency === undefined ? null : init.currency;
      this.transaction_date = init?.transaction_date === undefined ? null : init.transaction_date;
      this.counterparty = init?.counterparty === undefined ? null : init.counterparty;
      this.description = init?.description === undefined ? null : init.description;
      this.source_message_id =
        init?.source_message_id === undefined ? null : init.source_message_id;
      this.source_media_id = init?.source_media_id === undefined ? null : init.source_media_id;
      this.created_at = init?.created_at === undefined ? null : init.created_at;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'transactions';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: Transaction[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<Transaction>(
        'GET',
        Request.BuildUrl('/' + Transaction.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new Transaction(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      if (this.id === null || this.id.trim() === '') {
        this.id = Helper.GenerateUUID();
      }
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + Transaction.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + Transaction.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + Transaction.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }

  export class UserModelPreference {
    user_id!: string | null;
    text_analyze!: string | null;
    media_analyze!: string | null;
    summarize_analyze!: string | null;
    respond_chat!: string | null;
    contact_analyze!: string | null;
    updated_at!: Date | string | null;

    constructor(init?: Partial<UserModelPreference> | null) {
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.text_analyze = init?.text_analyze === undefined ? null : init.text_analyze;
      this.media_analyze = init?.media_analyze === undefined ? null : init.media_analyze;
      this.summarize_analyze =
        init?.summarize_analyze === undefined ? null : init.summarize_analyze;
      this.respond_chat = init?.respond_chat === undefined ? null : init.respond_chat;
      this.contact_analyze = init?.contact_analyze === undefined ? null : init.contact_analyze;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'user-model-preference';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: UserModelPreference[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<UserModelPreference>(
        'GET',
        Request.BuildUrl('/' + UserModelPreference.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new UserModelPreference(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + UserModelPreference.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + UserModelPreference.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + UserModelPreference.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }

  export class ModelRateLimit {
    id!: number | null;
    model!: string | null;
    tier!: string | null;
    rpm!: number | null;
    rpd!: number | null;
    tpm!: number | null;
    itpm!: number | null;
    rtpm!: number | null;
    updated_at!: Date | string | null;

    constructor(init?: Partial<ModelRateLimit> | null) {
      this.id = init?.id === undefined ? null : init.id;
      this.model = init?.model === undefined ? null : init.model;
      this.tier = init?.tier === undefined ? null : init.tier;
      this.rpm = init?.rpm === undefined ? null : init.rpm;
      this.rpd = init?.rpd === undefined ? null : init.rpd;
      this.tpm = init?.tpm === undefined ? null : init.tpm;
      this.itpm = init?.itpm === undefined ? null : init.itpm;
      this.rtpm = init?.rtpm === undefined ? null : init.rtpm;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    static CoreApiEndpointName = (): string => {
      return 'model-rate-limit';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: ModelRateLimit[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<ModelRateLimit>(
        'GET',
        Request.BuildUrl('/' + ModelRateLimit.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new ModelRateLimit(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + ModelRateLimit.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + ModelRateLimit.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + ModelRateLimit.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }
}
