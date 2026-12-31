import { Helper } from '#lib/helper/helper.sever.ts';
import { Request } from '#lib/request/standard.ts';

export namespace PgModels {
  export type UsersData = {
    id: string | null;
    email: string | null;
    password_hash: string | null;
    display_name: string | null;
    phone_number: string | null;
    created_at: Date | string | null;
    updated_at: Date | string | null;
  };

  export class Users {
    public id = $state<string | null>(null);
    email = $state<string | null>(null);
    password_hash = $state<string | null>(null);
    display_name = $state<string | null>(null);
    phone_number = $state<string | null>(null);
    created_at = $state<Date | string | null>(null);
    updated_at = $state<Date | string | null>(null);

    constructor(init?: Partial<UsersData> | null) {
      this.Assign(init);
    }

    static ToPlain = (init?: Partial<UsersData> | null): UsersData => ({
      id: init?.id === undefined ? null : init.id,
      email: init?.email === undefined ? null : init.email,
      password_hash: init?.password_hash === undefined ? null : init.password_hash,
      display_name: init?.display_name === undefined ? null : init.display_name,
      phone_number: init?.phone_number === undefined ? null : init.phone_number,
      created_at: init?.created_at === undefined ? null : init.created_at,
      updated_at: init?.updated_at === undefined ? null : init.updated_at,
    });

    public Assign(init?: Partial<UsersData> | null): void {
      this.id = init?.id === undefined ? null : init.id;
      this.email = init?.email === undefined ? null : init.email;
      this.password_hash = init?.password_hash === undefined ? null : init.password_hash;
      this.display_name = init?.display_name === undefined ? null : init.display_name;
      this.phone_number = init?.phone_number === undefined ? null : init.phone_number;
      this.created_at = init?.created_at === undefined ? null : init.created_at;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    public toJSON(): UsersData {
      return Users.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'users';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<UsersData>(
        'GET',
        Request.BuildUrl('/' + Users.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: UsersData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<UsersData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: UsersData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<UsersData>(
        'GET',
        Request.BuildUrl('/' + Users.CoreApiEndpointName()),
        Users.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => Users.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      if (this.id === null || this.id.trim() === '') {
        this.id = Helper.GenerateUUID();
      }
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + Users.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + Users.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + Users.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }

  export type AuthSessionData = {
    id: string | null;
    user_id: string | null;
    ip_address: string | null;
    revoked_at: Date | string | null;
    created_at: Date | string | null;
  };

  export class AuthSession {
    id = $state<string | null>(null);
    user_id = $state<string | null>(null);
    ip_address = $state<string | null>(null);
    revoked_at = $state<Date | string | null>(null);
    created_at = $state<Date | string | null>(null);

    constructor(init?: Partial<AuthSessionData> | null) {
      this.Assign(init);
    }

    static ToPlain = (init?: Partial<AuthSessionData> | null): AuthSessionData => ({
      id: init?.id === undefined ? null : init.id,
      user_id: init?.user_id === undefined ? null : init.user_id,
      ip_address: init?.ip_address === undefined ? null : init.ip_address,
      revoked_at: init?.revoked_at === undefined ? null : init.revoked_at,
      created_at: init?.created_at === undefined ? null : init.created_at,
    });

    public Assign(init?: Partial<AuthSessionData> | null): void {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.ip_address = init?.ip_address === undefined ? null : init.ip_address;
      this.revoked_at = init?.revoked_at === undefined ? null : init.revoked_at;
      this.created_at = init?.created_at === undefined ? null : init.created_at;
    }

    public toJSON(): AuthSessionData {
      return AuthSession.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'auth-session';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<AuthSessionData>(
        'GET',
        Request.BuildUrl('/' + AuthSession.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: AuthSessionData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<AuthSessionData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: AuthSessionData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<AuthSessionData>(
        'GET',
        Request.BuildUrl('/' + AuthSession.CoreApiEndpointName()),
        AuthSession.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => AuthSession.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      if (this.id === null || this.id.trim() === '') {
        this.id = Helper.GenerateUUID();
      }
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + AuthSession.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + AuthSession.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + AuthSession.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }

  export type UserAICredentialData = {
    user_id: string | null;
    gemini_api_key_enc: Uint8Array | string | null;
    tier: string | null;
    updated_at: Date | string | null;
  };

  export class UserAICredential {
    user_id = $state<string | null>(null);
    gemini_api_key_enc = $state<Uint8Array | string | null>(null);
    tier = $state<string | null>(null);
    updated_at = $state<Date | string | null>(null);

    constructor(init?: Partial<UserAICredentialData> | null) {
      this.Assign(init);
    }

    static ToPlain = (init?: Partial<UserAICredentialData> | null): UserAICredentialData => ({
      user_id: init?.user_id === undefined ? null : init.user_id,
      gemini_api_key_enc: init?.gemini_api_key_enc === undefined ? null : init.gemini_api_key_enc,
      tier: init?.tier === undefined ? null : init.tier,
      updated_at: init?.updated_at === undefined ? null : init.updated_at,
    });

    public Assign(init?: Partial<UserAICredentialData> | null): void {
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.gemini_api_key_enc =
        init?.gemini_api_key_enc === undefined ? null : init.gemini_api_key_enc;
      this.tier = init?.tier === undefined ? null : init.tier;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    public toJSON(): UserAICredentialData {
      return UserAICredential.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'user-ai-credentials';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<UserAICredentialData>(
        'GET',
        Request.BuildUrl('/' + UserAICredential.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: UserAICredentialData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<UserAICredentialData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: UserAICredentialData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<UserAICredentialData>(
        'GET',
        Request.BuildUrl('/' + UserAICredential.CoreApiEndpointName()),
        UserAICredential.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => UserAICredential.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + UserAICredential.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + UserAICredential.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + UserAICredential.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }

  export type BotSessionData = {
    id: string | null;
    user_id: string | null;
    phone_number: string | null;
    status: string | null;
    pairing_requested_at: Date | string | null;
    paired_at: Date | string | null;
    ended_at: Date | string | null;
    created_at: Date | string | null;
  };

  export class BotSession {
    id = $state<string | null>(null);
    user_id = $state<string | null>(null);
    phone_number = $state<string | null>(null);
    status = $state<string | null>(null);
    pairing_requested_at = $state<Date | string | null>(null);
    paired_at = $state<Date | string | null>(null);
    ended_at = $state<Date | string | null>(null);
    created_at = $state<Date | string | null>(null);

    constructor(init?: Partial<BotSessionData> | null) {
      this.Assign(init);
    }

    static ToPlain = (init?: Partial<BotSessionData> | null): BotSessionData => ({
      id: init?.id === undefined ? null : init.id,
      user_id: init?.user_id === undefined ? null : init.user_id,
      phone_number: init?.phone_number === undefined ? null : init.phone_number,
      status: init?.status === undefined ? null : init.status,
      pairing_requested_at:
        init?.pairing_requested_at === undefined ? null : init.pairing_requested_at,
      paired_at: init?.paired_at === undefined ? null : init.paired_at,
      ended_at: init?.ended_at === undefined ? null : init.ended_at,
      created_at: init?.created_at === undefined ? null : init.created_at,
    });

    public Assign(init?: Partial<BotSessionData> | null): void {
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

    public toJSON(): BotSessionData {
      return BotSession.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'bot-sessions';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<BotSessionData>(
        'GET',
        Request.BuildUrl('/' + BotSession.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: BotSessionData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<BotSessionData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: BotSessionData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<BotSessionData>(
        'GET',
        Request.BuildUrl('/' + BotSession.CoreApiEndpointName()),
        BotSession.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => BotSession.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      if (this.id === null || this.id.trim() === '') {
        this.id = Helper.GenerateUUID();
      }
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + BotSession.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + BotSession.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + BotSession.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }

  export type ConsentLogData = {
    id: number | null;
    user_id: string | null;
    granted: boolean | null;
    changed_at: Date | string | null;
    ip_address: string | null;
  };

  export class ConsentLog {
    id = $state<number | null>(null);
    user_id = $state<string | null>(null);
    granted = $state<boolean | null>(null);
    changed_at = $state<Date | string | null>(null);
    ip_address = $state<string | null>(null);

    constructor(init?: Partial<ConsentLogData> | null) {
      this.Assign(init);
    }

    static ToPlain = (init?: Partial<ConsentLogData> | null): ConsentLogData => ({
      id: init?.id === undefined ? null : init.id,
      user_id: init?.user_id === undefined ? null : init.user_id,
      granted: init?.granted === undefined ? null : init.granted,
      changed_at: init?.changed_at === undefined ? null : init.changed_at,
      ip_address: init?.ip_address === undefined ? null : init.ip_address,
    });

    public Assign(init?: Partial<ConsentLogData> | null): void {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.granted = init?.granted === undefined ? null : init.granted;
      this.changed_at = init?.changed_at === undefined ? null : init.changed_at;
      this.ip_address = init?.ip_address === undefined ? null : init.ip_address;
    }

    public toJSON(): ConsentLogData {
      return ConsentLog.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'consent-logs';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<ConsentLogData>(
        'GET',
        Request.BuildUrl('/' + ConsentLog.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: ConsentLogData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<ConsentLogData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: ConsentLogData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<ConsentLogData>(
        'GET',
        Request.BuildUrl('/' + ConsentLog.CoreApiEndpointName()),
        ConsentLog.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => ConsentLog.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + ConsentLog.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + ConsentLog.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + ConsentLog.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }

  export type UserConstraintPromptData = {
    user_id: string | null;
    threat_level_prompt: string | null;
    chat_type_prompt: string | null;
    transaction_prompt: string | null;
    updated_at: Date | string | null;
  };

  export class UserConstraintPrompt {
    user_id = $state<string | null>(null);
    threat_level_prompt = $state<string | null>(null);
    chat_type_prompt = $state<string | null>(null);
    transaction_prompt = $state<string | null>(null);
    updated_at = $state<Date | string | null>(null);

    constructor(init?: Partial<UserConstraintPromptData> | null) {
      this.Assign(init);
    }

    static ToPlain = (
      init?: Partial<UserConstraintPromptData> | null,
    ): UserConstraintPromptData => ({
      user_id: init?.user_id === undefined ? null : init.user_id,
      threat_level_prompt:
        init?.threat_level_prompt === undefined ? null : init.threat_level_prompt,
      chat_type_prompt: init?.chat_type_prompt === undefined ? null : init.chat_type_prompt,
      transaction_prompt: init?.transaction_prompt === undefined ? null : init.transaction_prompt,
      updated_at: init?.updated_at === undefined ? null : init.updated_at,
    });

    public Assign(init?: Partial<UserConstraintPromptData> | null): void {
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.threat_level_prompt =
        init?.threat_level_prompt === undefined ? null : init.threat_level_prompt;
      this.chat_type_prompt = init?.chat_type_prompt === undefined ? null : init.chat_type_prompt;
      this.transaction_prompt =
        init?.transaction_prompt === undefined ? null : init.transaction_prompt;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    public toJSON(): UserConstraintPromptData {
      return UserConstraintPrompt.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'user-custom-ai-prompts';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<UserConstraintPromptData>(
        'GET',
        Request.BuildUrl('/' + UserConstraintPrompt.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: UserConstraintPromptData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<UserConstraintPromptData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: UserConstraintPromptData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<UserConstraintPromptData>(
        'GET',
        Request.BuildUrl('/' + UserConstraintPrompt.CoreApiEndpointName()),
        UserConstraintPrompt.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => UserConstraintPrompt.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + UserConstraintPrompt.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + UserConstraintPrompt.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + UserConstraintPrompt.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }

  export type UserSettingsData = {
    user_id: string | null;
    capture_images: boolean | null;
    capture_documents: boolean | null;
    capture_audio: boolean | null;
    capture_video: boolean | null;
    track_transactions: boolean | null;
    monitoring_type: string | null;
    reply_when_online: boolean | null;
    auto_reply_enabled: boolean | null;
    idle_persona_description: string | null;
    idle_persona_style: string | null;
    idle_persona_boundaries: string | null;
    threat_sensitivity: string | null;
    dashboard_preferences: Record<string, unknown> | null;
    created_at: Date | string | null;
    updated_at: Date | string | null;
  };

  export class UserSettings {
    user_id = $state<string | null>(null);
    capture_images = $state<boolean | null>(null);
    capture_documents = $state<boolean | null>(null);
    capture_audio = $state<boolean | null>(null);
    capture_video = $state<boolean | null>(null);
    track_transactions = $state<boolean | null>(null);
    monitoring_type = $state<string | null>(null);
    reply_when_online = $state<boolean | null>(null);
    auto_reply_enabled = $state<boolean | null>(null);
    idle_persona_description = $state<string | null>(null);
    idle_persona_style = $state<string | null>(null);
    idle_persona_boundaries = $state<string | null>(null);
    threat_sensitivity = $state<string | null>(null);
    dashboard_preferences = $state<Record<string, unknown> | null>(null);
    created_at = $state<Date | string | null>(null);
    updated_at = $state<Date | string | null>(null);

    constructor(init?: Partial<UserSettingsData> | null) {
      this.Assign(init);
    }

    static ToPlain = (init?: Partial<UserSettingsData> | null): UserSettingsData => ({
      user_id: init?.user_id === undefined ? null : init.user_id,
      capture_images: init?.capture_images === undefined ? null : init.capture_images,
      capture_documents: init?.capture_documents === undefined ? null : init.capture_documents,
      capture_audio: init?.capture_audio === undefined ? null : init.capture_audio,
      capture_video: init?.capture_video === undefined ? null : init.capture_video,
      track_transactions: init?.track_transactions === undefined ? null : init.track_transactions,
      monitoring_type: init?.monitoring_type === undefined ? null : init.monitoring_type,
      reply_when_online: init?.reply_when_online === undefined ? null : init.reply_when_online,
      auto_reply_enabled: init?.auto_reply_enabled === undefined ? null : init.auto_reply_enabled,
      idle_persona_description:
        init?.idle_persona_description === undefined ? null : init.idle_persona_description,
      idle_persona_style: init?.idle_persona_style === undefined ? null : init.idle_persona_style,
      idle_persona_boundaries:
        init?.idle_persona_boundaries === undefined ? null : init.idle_persona_boundaries,
      threat_sensitivity: init?.threat_sensitivity === undefined ? null : init.threat_sensitivity,
      dashboard_preferences:
        init?.dashboard_preferences === undefined ? null : init.dashboard_preferences,
      created_at: init?.created_at === undefined ? null : init.created_at,
      updated_at: init?.updated_at === undefined ? null : init.updated_at,
    });

    public Assign(init?: Partial<UserSettingsData> | null): void {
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

    public toJSON(): UserSettingsData {
      return UserSettings.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'user-settings';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<UserSettingsData>(
        'GET',
        Request.BuildUrl('/' + UserSettings.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: UserSettingsData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<UserSettingsData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: UserSettingsData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<UserSettingsData>(
        'GET',
        Request.BuildUrl('/' + UserSettings.CoreApiEndpointName()),
        UserSettings.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => UserSettings.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + UserSettings.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + UserSettings.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + UserSettings.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }

  export type UserPreferredChatTypeData = {
    id: number | null;
    user_id: string | null;
    chat_type: string | null;
    weight: number | null;
    updated_at: Date | string | null;
  };

  export class UserPreferredChatType {
    id = $state<number | null>(null);
    user_id = $state<string | null>(null);
    chat_type = $state<string | null>(null);
    weight = $state<number | null>(null);
    updated_at = $state<Date | string | null>(null);

    constructor(init?: Partial<UserPreferredChatTypeData> | null) {
      this.Assign(init);
    }

    static ToPlain = (
      init?: Partial<UserPreferredChatTypeData> | null,
    ): UserPreferredChatTypeData => ({
      id: init?.id === undefined ? null : init.id,
      user_id: init?.user_id === undefined ? null : init.user_id,
      chat_type: init?.chat_type === undefined ? null : init.chat_type,
      weight: init?.weight === undefined ? null : init.weight,
      updated_at: init?.updated_at === undefined ? null : init.updated_at,
    });

    public Assign(init?: Partial<UserPreferredChatTypeData> | null): void {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.chat_type = init?.chat_type === undefined ? null : init.chat_type;
      this.weight = init?.weight === undefined ? null : init.weight;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    public toJSON(): UserPreferredChatTypeData {
      return UserPreferredChatType.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'user-preferred-chat-types';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<UserPreferredChatTypeData>(
        'GET',
        Request.BuildUrl('/' + UserPreferredChatType.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: UserPreferredChatTypeData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<UserPreferredChatTypeData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: UserPreferredChatTypeData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<UserPreferredChatTypeData>(
        'GET',
        Request.BuildUrl('/' + UserPreferredChatType.CoreApiEndpointName()),
        UserPreferredChatType.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => UserPreferredChatType.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + UserPreferredChatType.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + UserPreferredChatType.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + UserPreferredChatType.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }

  export type UserPreferredRelationTypeData = {
    id: number | null;
    user_id: string | null;
    relation_type: string | null;
    weight: number | null;
    updated_at: Date | string | null;
  };

  export class UserPreferredRelationType {
    id = $state<number | null>(null);
    user_id = $state<string | null>(null);
    relation_type = $state<string | null>(null);
    weight = $state<number | null>(null);
    updated_at = $state<Date | string | null>(null);

    constructor(init?: Partial<UserPreferredRelationTypeData> | null) {
      this.Assign(init);
    }

    static ToPlain = (
      init?: Partial<UserPreferredRelationTypeData> | null,
    ): UserPreferredRelationTypeData => ({
      id: init?.id === undefined ? null : init.id,
      user_id: init?.user_id === undefined ? null : init.user_id,
      relation_type: init?.relation_type === undefined ? null : init.relation_type,
      weight: init?.weight === undefined ? null : init.weight,
      updated_at: init?.updated_at === undefined ? null : init.updated_at,
    });

    public Assign(init?: Partial<UserPreferredRelationTypeData> | null): void {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.relation_type = init?.relation_type === undefined ? null : init.relation_type;
      this.weight = init?.weight === undefined ? null : init.weight;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    public toJSON(): UserPreferredRelationTypeData {
      return UserPreferredRelationType.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'user-preferred-relation-types';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<UserPreferredRelationTypeData>(
        'GET',
        Request.BuildUrl('/' + UserPreferredRelationType.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: UserPreferredRelationTypeData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<UserPreferredRelationTypeData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: UserPreferredRelationTypeData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<UserPreferredRelationTypeData>(
        'GET',
        Request.BuildUrl('/' + UserPreferredRelationType.CoreApiEndpointName()),
        UserPreferredRelationType.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => UserPreferredRelationType.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + UserPreferredRelationType.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + UserPreferredRelationType.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + UserPreferredRelationType.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }

  export type PrivacyRelationExclusionData = {
    id: number | null;
    user_id: string | null;
    relation: string | null;
    created_at: Date | string | null;
  };

  export class PrivacyRelationExclusion {
    id = $state<number | null>(null);
    user_id = $state<string | null>(null);
    relation = $state<string | null>(null);
    created_at = $state<Date | string | null>(null);

    constructor(init?: Partial<PrivacyRelationExclusionData> | null) {
      this.Assign(init);
    }

    static ToPlain = (
      init?: Partial<PrivacyRelationExclusionData> | null,
    ): PrivacyRelationExclusionData => ({
      id: init?.id === undefined ? null : init.id,
      user_id: init?.user_id === undefined ? null : init.user_id,
      relation: init?.relation === undefined ? null : init.relation,
      created_at: init?.created_at === undefined ? null : init.created_at,
    });

    public Assign(init?: Partial<PrivacyRelationExclusionData> | null): void {
      this.id = init?.id === undefined ? null : init.id;
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.relation = init?.relation === undefined ? null : init.relation;
      this.created_at = init?.created_at === undefined ? null : init.created_at;
    }

    public toJSON(): PrivacyRelationExclusionData {
      return PrivacyRelationExclusion.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'privacy-relation-exclusions';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<PrivacyRelationExclusionData>(
        'GET',
        Request.BuildUrl('/' + PrivacyRelationExclusion.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: PrivacyRelationExclusionData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<PrivacyRelationExclusionData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: PrivacyRelationExclusionData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<PrivacyRelationExclusionData>(
        'GET',
        Request.BuildUrl('/' + PrivacyRelationExclusion.CoreApiEndpointName()),
        PrivacyRelationExclusion.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => PrivacyRelationExclusion.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + PrivacyRelationExclusion.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + PrivacyRelationExclusion.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + PrivacyRelationExclusion.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }

  export type ChatEntitiesData = {
    id: string | null;
    user_id: string | null;
    wa_jid: string | null;
    kind: string | null;
    display_name: string | null;
    relation: string | null;
    classified_at: Date | string | null;
    classified_by: string | null;
    nomor: string | null;
    awasi: boolean | null;
    created_at: Date | string | null;
    updated_at: Date | string | null;
  };

  export class ChatEntities {
    id = $state<string | null>(null);
    user_id = $state<string | null>(null);
    wa_jid = $state<string | null>(null);
    kind = $state<string | null>(null);
    display_name = $state<string | null>(null);
    relation = $state<string | null>(null);
    classified_at = $state<Date | string | null>(null);
    classified_by = $state<string | null>(null);
    nomor = $state<string | null>(null);
    awasi = $state<boolean | null>(null);
    created_at = $state<Date | string | null>(null);
    updated_at = $state<Date | string | null>(null);

    constructor(init?: Partial<ChatEntitiesData> | null) {
      this.Assign(init);
    }

    static ToPlain = (init?: Partial<ChatEntitiesData> | null): ChatEntitiesData => ({
      id: init?.id === undefined ? null : init.id,
      user_id: init?.user_id === undefined ? null : init.user_id,
      wa_jid: init?.wa_jid === undefined ? null : init.wa_jid,
      kind: init?.kind === undefined ? null : init.kind,
      display_name: init?.display_name === undefined ? null : init.display_name,
      relation: init?.relation === undefined ? null : init.relation,
      classified_at: init?.classified_at === undefined ? null : init.classified_at,
      classified_by: init?.classified_by === undefined ? null : init.classified_by,
      nomor: init?.nomor === undefined ? null : init.nomor,
      awasi: init?.awasi === undefined ? null : init.awasi,
      created_at: init?.created_at === undefined ? null : init.created_at,
      updated_at: init?.updated_at === undefined ? null : init.updated_at,
    });

    public Assign(init?: Partial<ChatEntitiesData> | null): void {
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

    public toJSON(): ChatEntitiesData {
      return ChatEntities.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'chat-entities';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<ChatEntitiesData>(
        'GET',
        Request.BuildUrl('/' + ChatEntities.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: ChatEntitiesData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<ChatEntitiesData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: ChatEntitiesData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<ChatEntitiesData>(
        'GET',
        Request.BuildUrl('/' + ChatEntities.CoreApiEndpointName()),
        ChatEntities.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => ChatEntities.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      if (this.id === null || this.id.trim() === '') {
        this.id = Helper.GenerateUUID();
      }
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + ChatEntities.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + ChatEntities.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + ChatEntities.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }

  export type ScheduledChatData = {
    id: string | null;
    user_id: string | null;
    target_jid: string | null;
    target_kind: string | null;
    message_text: string | null;
    scheduled_at: Date | string | null;
    hari: string[] | null;
    last_taked_at: Date | string | null;
    nomor: number | null;
    display_name: string | null;
    relation: string | null;
    created_at: Date | string | null;
    updated_at: Date | string | null;
  };

  export class ScheduledChat {
    id = $state<string | null>(null);
    user_id = $state<string | null>(null);
    target_jid = $state<string | null>(null);
    target_kind = $state<string | null>(null);
    message_text = $state<string | null>(null);
    scheduled_at = $state<Date | string | null>(null);
    hari = $state<string[] | null>(null);
    last_taked_at = $state<Date | string | null>(null);
    nomor = $state<number | null>(null);
    display_name = $state<string | null>(null);
    relation = $state<string | null>(null);
    created_at = $state<Date | string | null>(null);
    updated_at = $state<Date | string | null>(null);

    constructor(init?: Partial<ScheduledChatData> | null) {
      this.Assign(init);
    }

    static ToPlain = (init?: Partial<ScheduledChatData> | null): ScheduledChatData => ({
      id: init?.id === undefined ? null : init.id,
      user_id: init?.user_id === undefined ? null : init.user_id,
      target_jid: init?.target_jid === undefined ? null : init.target_jid,
      target_kind: init?.target_kind === undefined ? null : init.target_kind,
      message_text: init?.message_text === undefined ? null : init.message_text,
      scheduled_at: init?.scheduled_at === undefined ? null : init.scheduled_at,
      hari: init?.hari === undefined ? null : init.hari,
      last_taked_at: init?.last_taked_at === undefined ? null : init.last_taked_at,
      nomor: init?.nomor === undefined ? null : init.nomor,
      display_name: init?.display_name === undefined ? null : init.display_name,
      relation: init?.relation === undefined ? null : init.relation,
      created_at: init?.created_at === undefined ? null : init.created_at,
      updated_at: init?.updated_at === undefined ? null : init.updated_at,
    });

    public Assign(init?: Partial<ScheduledChatData> | null): void {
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

    public toJSON(): ScheduledChatData {
      return ScheduledChat.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'scheduled-chats';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<ScheduledChatData>(
        'GET',
        Request.BuildUrl('/' + ScheduledChat.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: ScheduledChatData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<ScheduledChatData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: ScheduledChatData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<ScheduledChatData>(
        'GET',
        Request.BuildUrl('/' + ScheduledChat.CoreApiEndpointName()),
        ScheduledChat.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => ScheduledChat.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      if (this.id === null || this.id.trim() === '') {
        this.id = Helper.GenerateUUID();
      }
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + ScheduledChat.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + ScheduledChat.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + ScheduledChat.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }

  export type TransactionData = {
    id: string | null;
    user_id: string | null;
    type: string | null;
    amount: number | null;
    currency: string | null;
    transaction_date: Date | string | null;
    counterparty: string | null;
    description: string | null;
    source_message_id: string | null;
    source_media_id: string | null;
    created_at: Date | string | null;
    updated_at: Date | string | null;
  };

  export class Transaction {
    id = $state<string | null>(null);
    user_id = $state<string | null>(null);
    type = $state<string | null>(null);
    amount = $state<number | null>(null);
    currency = $state<string | null>(null);
    transaction_date = $state<Date | string | null>(null);
    counterparty = $state<string | null>(null);
    description = $state<string | null>(null);
    source_message_id = $state<string | null>(null);
    source_media_id = $state<string | null>(null);
    created_at = $state<Date | string | null>(null);
    updated_at = $state<Date | string | null>(null);

    constructor(init?: Partial<TransactionData> | null) {
      this.Assign(init);
    }

    static ToPlain = (init?: Partial<TransactionData> | null): TransactionData => ({
      id: init?.id === undefined ? null : init.id,
      user_id: init?.user_id === undefined ? null : init.user_id,
      type: init?.type === undefined ? null : init.type,
      amount: init?.amount === undefined ? null : init.amount,
      currency: init?.currency === undefined ? null : init.currency,
      transaction_date: init?.transaction_date === undefined ? null : init.transaction_date,
      counterparty: init?.counterparty === undefined ? null : init.counterparty,
      description: init?.description === undefined ? null : init.description,
      source_message_id: init?.source_message_id === undefined ? null : init.source_message_id,
      source_media_id: init?.source_media_id === undefined ? null : init.source_media_id,
      created_at: init?.created_at === undefined ? null : init.created_at,
      updated_at: init?.updated_at === undefined ? null : init.updated_at,
    });

    public Assign(init?: Partial<TransactionData> | null): void {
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

    public toJSON(): TransactionData {
      return Transaction.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'transactions';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<TransactionData>(
        'GET',
        Request.BuildUrl('/' + Transaction.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: TransactionData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<TransactionData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: TransactionData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<TransactionData>(
        'GET',
        Request.BuildUrl('/' + Transaction.CoreApiEndpointName()),
        Transaction.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => Transaction.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      if (this.id === null || this.id.trim() === '') {
        this.id = Helper.GenerateUUID();
      }
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + Transaction.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + Transaction.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + Transaction.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }

  export type UserModelPreferenceData = {
    user_id: string | null;
    text_analyze: string | null;
    media_analyze: string | null;
    summarize_analyze: string | null;
    respond_chat: string | null;
    contact_analyze: string | null;
    updated_at: Date | string | null;
  };

  export class UserModelPreference {
    user_id = $state<string | null>(null);
    text_analyze = $state<string | null>(null);
    media_analyze = $state<string | null>(null);
    summarize_analyze = $state<string | null>(null);
    respond_chat = $state<string | null>(null);
    contact_analyze = $state<string | null>(null);
    updated_at = $state<Date | string | null>(null);

    constructor(init?: Partial<UserModelPreferenceData> | null) {
      this.Assign(init);
    }

    static ToPlain = (init?: Partial<UserModelPreferenceData> | null): UserModelPreferenceData => ({
      user_id: init?.user_id === undefined ? null : init.user_id,
      text_analyze: init?.text_analyze === undefined ? null : init.text_analyze,
      media_analyze: init?.media_analyze === undefined ? null : init.media_analyze,
      summarize_analyze: init?.summarize_analyze === undefined ? null : init.summarize_analyze,
      respond_chat: init?.respond_chat === undefined ? null : init.respond_chat,
      contact_analyze: init?.contact_analyze === undefined ? null : init.contact_analyze,
      updated_at: init?.updated_at === undefined ? null : init.updated_at,
    });

    public Assign(init?: Partial<UserModelPreferenceData> | null): void {
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.text_analyze = init?.text_analyze === undefined ? null : init.text_analyze;
      this.media_analyze = init?.media_analyze === undefined ? null : init.media_analyze;
      this.summarize_analyze =
        init?.summarize_analyze === undefined ? null : init.summarize_analyze;
      this.respond_chat = init?.respond_chat === undefined ? null : init.respond_chat;
      this.contact_analyze = init?.contact_analyze === undefined ? null : init.contact_analyze;
      this.updated_at = init?.updated_at === undefined ? null : init.updated_at;
    }

    public toJSON(): UserModelPreferenceData {
      return UserModelPreference.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'user-model-preference';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<UserModelPreferenceData>(
        'GET',
        Request.BuildUrl('/' + UserModelPreference.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: UserModelPreferenceData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<UserModelPreferenceData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: UserModelPreferenceData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<UserModelPreferenceData>(
        'GET',
        Request.BuildUrl('/' + UserModelPreference.CoreApiEndpointName()),
        UserModelPreference.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => UserModelPreference.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + UserModelPreference.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + UserModelPreference.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + UserModelPreference.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }

  export type ModelRateLimitData = {
    id: number | null;
    model: string | null;
    tier: string | null;
    rpm: number | null;
    rpd: number | null;
    tpm: number | null;
    itpm: number | null;
    rtpm: number | null;
    updated_at: Date | string | null;
  };

  export class ModelRateLimit {
    id = $state<number | null>(null);
    model = $state<string | null>(null);
    tier = $state<string | null>(null);
    rpm = $state<number | null>(null);
    rpd = $state<number | null>(null);
    tpm = $state<number | null>(null);
    itpm = $state<number | null>(null);
    rtpm = $state<number | null>(null);
    updated_at = $state<Date | string | null>(null);

    constructor(init?: Partial<ModelRateLimitData> | null) {
      this.Assign(init);
    }

    static ToPlain = (init?: Partial<ModelRateLimitData> | null): ModelRateLimitData => ({
      id: init?.id === undefined ? null : init.id,
      model: init?.model === undefined ? null : init.model,
      tier: init?.tier === undefined ? null : init.tier,
      rpm: init?.rpm === undefined ? null : init.rpm,
      rpd: init?.rpd === undefined ? null : init.rpd,
      tpm: init?.tpm === undefined ? null : init.tpm,
      itpm: init?.itpm === undefined ? null : init.itpm,
      rtpm: init?.rtpm === undefined ? null : init.rtpm,
      updated_at: init?.updated_at === undefined ? null : init.updated_at,
    });

    public Assign(init?: Partial<ModelRateLimitData> | null): void {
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

    public toJSON(): ModelRateLimitData {
      return ModelRateLimit.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'model-rate-limit';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<ModelRateLimitData>(
        'GET',
        Request.BuildUrl('/' + ModelRateLimit.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: ModelRateLimitData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<ModelRateLimitData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: ModelRateLimitData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<ModelRateLimitData>(
        'GET',
        Request.BuildUrl('/' + ModelRateLimit.CoreApiEndpointName()),
        ModelRateLimit.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => ModelRateLimit.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + ModelRateLimit.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + ModelRateLimit.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + ModelRateLimit.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }
}
