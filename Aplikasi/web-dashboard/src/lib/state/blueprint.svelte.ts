import { ConfigCache } from '#lib/cache/config.ts';
import { Helper } from '#lib/helper/helper.sever.ts';
import { ModelsEnums } from '#lib/models/enums.ts';
import { MioModels } from '#lib/models/models_mIO.svelte.ts';
import { MsModels } from '#lib/models/models_ms.svelte.ts';
import { PgModels } from '#lib/models/models_pg.svelte.ts';
import { BotWAWs } from '#lib/websocket_payload/payload.ts';
import { MessagesChat as mc } from './global.svelte';
import { BotWhatsappState as bws } from './global.svelte';
import { UsersDataState as uds } from './global.svelte';
import { MediaChat as mdc } from './global.svelte';
// Kalo Get Tuh dari database
// Kalo Update dari ui interaction jadi skema nya method update itu akan mengupdate field yang hanya tidak null
// Kalo Delete hapus dari database dulu, kalau berhasil baru hapus dari state lokal
// Kalo Create post ke database dulu, kalau 200 atau 201 baru masukkan ke state lokal
export namespace GlobalBlueprint {
  export class DevicesTypeState {
    private type = $state<'MOBILE' | 'DEKSTOP' | null>(null);

    constructor(type: 'MOBILE' | 'DEKSTOP' | null = null) {
      this.type = type;
    }

    static Init = (): DevicesTypeState => {
      return new DevicesTypeState(null);
    };

    setMobile = (): void => {
      this.type = 'MOBILE';
    };

    setDekstop = (): void => {
      this.type = 'DEKSTOP';
    };

    isMobile = (): boolean => {
      return this.type === 'MOBILE';
    };

    isDekstop = (): boolean => {
      return this.type === 'DEKSTOP';
    };
  }

  export class BotWhatsappState {
    wsconnection = $state<WebSocket | null>(null);
    private status = $state<'PAIRING' | 'PAIRED' | 'UNPAIRING' | 'UNPAIRED' | null>(null);
    pairing_code = $state<string | null>(null);
    private onMessage: ((e: MessageEvent) => void) | null = null;
    private onClose: (() => void) | null = null;
    private boundWs: WebSocket | null = null;
    private ceSaveTimer: ReturnType<typeof setTimeout> | null = null;

    constructor(
      d: 'PAIRING' | 'PAIRED' | 'UNPAIRING' | 'UNPAIRED' | null = null,
      wsconnection: WebSocket | null = null,
    ) {
      this.status = d;
      this.wsconnection = wsconnection;
      this.pairing_code = null;
    }

    static Init = (): BotWhatsappState => {
      return new BotWhatsappState(null, null);
    };

    private scheduleChatEntitiesSave = (delay = 300): void => {
      if (typeof window === 'undefined' || typeof sessionStorage === 'undefined') {
        return;
      }

      if (this.ceSaveTimer !== null) {
        clearTimeout(this.ceSaveTimer);
      }

      this.ceSaveTimer = setTimeout(() => {
        this.ceSaveTimer = null;
        this.writeChatEntitiesNow();
      }, delay);
    };

    private writeChatEntitiesNow = (): void => {
      if (typeof window === 'undefined' || typeof sessionStorage === 'undefined') {
        return;
      }

      if (uds.ce === null) {
        sessionStorage.removeItem('chat_entities');
        return;
      }

      sessionStorage.setItem('chat_entities', JSON.stringify($state.snapshot(uds.ce)));
    };

    flushChatEntitiesSave = (): void => {
      if (this.ceSaveTimer !== null) {
        clearTimeout(this.ceSaveTimer);
        this.ceSaveTimer = null;
        this.writeChatEntitiesNow();
      }
    };

    // Memasang koneksi WebSocket setelah state diinisialisasi
    AddWebSocketConnection = (ws: WebSocket): void => {
      if (this.wsconnection !== ws) {
        this.DetachListener();
        this.wsconnection = ws;
      }
      this.GetMessage();
    };

    // Memasangkan Get Message yang selalu siap mendapatkan data informasi dari aplikasi bot dan langsung assign ke dalam data
    GetMessage = (): void => {
      const ws = this.wsconnection;
      if (ws === null || ws.readyState === WebSocket.CLOSED) {
        return;
      }

      if (this.boundWs === ws && this.onMessage !== null) {
        return;
      }

      this.DetachListener();

      const {
        PairingInformation,
        PairingInformationEnums,
        SessionStatus,
        SessionStatusEnums,
        NotificationRealtime,
        NotificationRealtimeEnums,
      } = BotWAWs.EventFromApplication.Enums;

      const onMessage = async (e: MessageEvent): Promise<void> => {
        const ev = BotWAWs.EventFromApplication.EventMessage.Catch(e);
        if (ev === null) return;

        if (ev.event === PairingInformation) {
          const payload =
            ev.payload as BotWAWs.EventFromApplication.Payload.PairingInformationPayload | null;
          if (payload === null || typeof payload !== 'object' || Array.isArray(payload)) {
            return;
          }

          switch (payload.status) {
            case PairingInformationEnums.FailedPairing:
              this.setUnpaired();
              this.pairing_code = null;
              break;
            case PairingInformationEnums.Pairing:
              this.setPairing();
              this.pairing_code = null;
              break;
            case PairingInformationEnums.Code:
              this.setPairing();
              this.pairing_code =
                typeof payload.code === 'string' && payload.code.trim() !== ''
                  ? payload.code
                  : null;
              break;
            case PairingInformationEnums.Paired:
              this.setPaired();
              this.pairing_code = null;
              break;
            case PairingInformationEnums.Unpairing:
              this.setUnpairing();
              this.pairing_code = null;
              break;
            case PairingInformationEnums.Unpaired:
              this.setUnpaired();
              this.pairing_code = null;
              break;
          }
          return;
        }

        if (ev.event === SessionStatus) {
          const sessionStatus =
            ev.payload as BotWAWs.EventFromApplication.Payload.SessionStatusPayload | null;
          if (sessionStatus === SessionStatusEnums.Connected) {
            this.setPaired();
            this.pairing_code = null;
          } else if (sessionStatus === SessionStatusEnums.NotConnected) {
            this.setUnpaired();
            this.pairing_code = null;
          }
          return;
        }

        if (ev.event === NotificationRealtime) {
          const payload =
            ev.payload as BotWAWs.EventFromApplication.Payload.RealtimeNotificationPayload | null;
          if (payload === null || typeof payload !== 'object' || Array.isArray(payload)) {
            return;
          }

          switch (payload.type) {
            case NotificationRealtimeEnums.NewMessages: {
              const data = payload.payload as MsModels.Message;
              const key = data.id;
              if (key === null || key === undefined || key === '') break;

              const next = new MsModels.Message(data);
              mc.messages =
                mc.messages === null ? { [key]: next } : { ...mc.messages, [key]: next };

              if (next.has_media === true) {
                const ext = next.media?.[0]?.extension;
                if (ext === null || ext === undefined || ext === '') break;

                const media = new MioModels.Media({
                  user_id: next.user_id,
                  message_id: key,
                  category: Helper.GetMediaCategory(ext),
                  extension: ext,
                });

                const status = await media.Get();
                if (status === 200 && media.message_id !== null && media.message_id !== '') {
                  mdc.Set(media.toJSON());
                }
              }
              break;
            }
            case NotificationRealtimeEnums.EditMessages: {
              const data = payload.payload as MsModels.Message;
              const key = data.id;
              if (key === null || key === undefined || key === '') break;
              if (mc.messages === null) break;

              const existing = Object.prototype.hasOwnProperty.call(mc.messages, key)
                ? mc.messages[key]
                : undefined;
              if (existing === undefined) break;

              existing.Assign(data);
              break;
            }
            case NotificationRealtimeEnums.NewChatEntities: {
              const data = payload.payload as PgModels.ChatEntities;
              const key = data.id;
              if (key === null || key === undefined || key === '') break;

              const next = new PgModels.ChatEntities(data);
              uds.ce = uds.ce === null ? { [key]: next } : { ...uds.ce, [key]: next };
              this.scheduleChatEntitiesSave();
              break;
            }
            case NotificationRealtimeEnums.NewTransaction: {
              const data = payload.payload as PgModels.Transaction;
              const key = data.id;
              if (key === null || key === undefined || key === '') break;

              const next = new PgModels.Transaction(data);
              uds.t = uds.t === null ? { [key]: next } : { ...uds.t, [key]: next };
              break;
            }
            case NotificationRealtimeEnums.NewBotSessions: {
              const data = payload.payload as PgModels.BotSession;
              uds.bs = new PgModels.BotSession(data);
              break;
            }
            case NotificationRealtimeEnums.EditBotSessions: {
              const data = payload.payload as PgModels.BotSession;
              if (uds.bs === null) break;

              uds.bs = new PgModels.BotSession(data);
              break;
            }
          }
          return;
        }

        // Event lain (LLM_CREDENTIAL, SEND_MESSAGE_STATUS, CREDENTIAL_NOT_VALID) belum dipakai di MVP
      };

      const onClose = (): void => {
        this.flushChatEntitiesSave();
        this.DetachListener();
        if (this.wsconnection === ws) {
          this.wsconnection = null;
          this.status = null;
          this.pairing_code = null;
        }
      };

      this.boundWs = ws;
      this.onMessage = onMessage;
      this.onClose = onClose;

      ws.addEventListener('message', onMessage);
      ws.addEventListener('close', onClose);
    };

    DetachListener = (): void => {
      this.flushChatEntitiesSave();
      if (this.boundWs !== null) {
        if (this.onMessage !== null) {
          this.boundWs.removeEventListener('message', this.onMessage);
        }
        if (this.onClose !== null) {
          this.boundWs.removeEventListener('close', this.onClose);
        }
      }
      this.boundWs = null;
      this.onMessage = null;
      this.onClose = null;
    };

    // Beberapa Action yang akan dilakukan
    CheckStatus = (cred: Partial<PgModels.UsersData>): number => {
      if (this.wsconnection === null) {
        return 503;
      }

      const req = new BotWAWs.ActionFromUser.Payload(
        BotWAWs.ActionFromUser.Enums.ActionCheckStatus,
        new PgModels.Users(cred),
        null,
      );

      return req.Send(this.wsconnection);
    };

    Pairing = (cred: Partial<PgModels.UsersData>): number => {
      if (this.wsconnection === null) {
        return 503;
      }

      const req = new BotWAWs.ActionFromUser.Payload(
        BotWAWs.ActionFromUser.Enums.ActionPairing,
        new PgModels.Users(cred),
        null,
      );

      return req.Send(this.wsconnection);
    };

    Unpairing = (cred: Partial<PgModels.UsersData>): number => {
      if (this.wsconnection === null) {
        return 503;
      }

      const req = new BotWAWs.ActionFromUser.Payload(
        BotWAWs.ActionFromUser.Enums.ActionUnpairing,
        new PgModels.Users(cred),
        null,
      );

      return req.Send(this.wsconnection);
    };

    private setPairing = (): void => {
      this.status = 'PAIRING';
    };

    private setPaired = (): void => {
      this.status = 'PAIRED';
    };

    private setUnpairing = (): void => {
      this.status = 'UNPAIRING';
    };

    private setUnpaired = (): void => {
      this.status = 'UNPAIRED';
    };

    isPairing = (): boolean => {
      return this.status === 'PAIRING';
    };

    isPaired = (): boolean => {
      return this.status === 'PAIRED';
    };

    isUnpairing = (): boolean => {
      return this.status === 'UNPAIRING';
    };

    isUnpair = (): boolean => {
      return this.status === 'UNPAIRED';
    };

    Reset = (): void => {
      this.flushChatEntitiesSave();
      const ws = this.wsconnection;
      this.DetachListener();
      this.wsconnection = null;
      this.status = null;
      this.pairing_code = null;
      if (ws !== null && ws.readyState !== WebSocket.CLOSED) {
        ws.close();
      }
    };
  }

  export class UserDataState {
    u = $state<PgModels.Users | null>(null);
    as = $state<PgModels.AuthSession | null>(null);
    uac = $state<PgModels.UserAICredential | null>(null);
    bs = $state<PgModels.BotSession | null>(null);
    cl = $state<PgModels.ConsentLog | null>(null);
    ump = $state<PgModels.UserModelPreference | null>(null);
    ucp = $state<PgModels.UserConstraintPrompt | null>(null);
    us = $state<PgModels.UserSettings | null>(null);
    upct = $state<Record<string, PgModels.UserPreferredChatType> | null>(null);
    uprt = $state<Record<string, PgModels.UserPreferredRelationType> | null>(null);
    pre = $state<Record<string, PgModels.PrivacyRelationExclusion> | null>(null);
    ce = $state<Record<string, PgModels.ChatEntities> | null>(null);
    sc = $state<Record<string, PgModels.ScheduledChat> | null>(null);
    t = $state<Record<string, PgModels.Transaction> | null>(null);

    constructor(init?: Partial<UserDataState>) {
      this.u = init?.u === undefined ? null : init.u;
      this.as = init?.as === undefined ? null : init.as;
      this.uac = init?.uac === undefined ? null : init.uac;
      this.bs = init?.bs === undefined ? null : init.bs;
      this.cl = init?.cl === undefined ? null : init.cl;
      this.ump = init?.ump === undefined ? null : init.ump;
      this.ucp = init?.ucp === undefined ? null : init.ucp;
      this.us = init?.us === undefined ? null : init.us;
      this.upct = init?.upct === undefined ? null : init.upct;
      this.uprt = init?.uprt === undefined ? null : init.uprt;
      this.pre = init?.pre === undefined ? null : init.pre;
      this.ce = init?.ce === undefined ? null : init.ce;
      this.sc = init?.sc === undefined ? null : init.sc;
      this.t = init?.t === undefined ? null : init.t;

      this.getSessionStorage();
    }

    static Init = (): UserDataState => {
      const state = new UserDataState();
      state.getSessionStorage();
      return state;
    };

    // SessionStorage helper
    private writeSessionStorage = (key: string, value: unknown): void => {
      if (typeof window === 'undefined' || typeof sessionStorage === 'undefined') {
        return;
      }

      if (value === null || value === undefined) {
        sessionStorage.removeItem(key);
        return;
      }

      sessionStorage.setItem(key, JSON.stringify($state.snapshot(value)));
    };

    // Per-entity SessionStorage setters
    private setUsersToSessionStorage = (): void => {
      this.writeSessionStorage('users', this.u);
    };

    private setAuthSessionToSessionStorage = (): void => {
      this.writeSessionStorage('auth_session', this.as);
    };

    private setUserAICredentialToSessionStorage = (): void => {
      this.writeSessionStorage('user_ai_credential', this.uac);
    };

    private setBotSessionToSessionStorage = (): void => {
      this.writeSessionStorage('bot_session', this.bs);
    };

    private setConsentLogToSessionStorage = (): void => {
      this.writeSessionStorage('consent_log', this.cl);
    };

    private setUserModelPreferenceToSessionStorage = (): void => {
      this.writeSessionStorage('user_model_preference', this.ump);
    };

    private setUserConstraintPromptToSessionStorage = (): void => {
      this.writeSessionStorage('user_constraint_prompt', this.ucp);
    };

    private setUserSettingsToSessionStorage = (): void => {
      this.writeSessionStorage('user_settings', this.us);
    };

    private setUserPreferredChatTypeToSessionStorage = (): void => {
      this.writeSessionStorage('user_preferred_chat_type', this.upct);
    };

    private setUserPreferredRelationTypeToSessionStorage = (): void => {
      this.writeSessionStorage('user_preferred_relation_type', this.uprt);
    };

    private setPrivacyRelationExclusionToSessionStorage = (): void => {
      this.writeSessionStorage('privacy_relation_exclusion', this.pre);
    };

    private setChatEntitiesToSessionStorage = (): void => {
      this.writeSessionStorage('chat_entities', this.ce);
    };

    private setScheduledChatToSessionStorage = (): void => {
      this.writeSessionStorage('scheduled_chat', this.sc);
    };

    private setTransactionToSessionStorage = (): void => {
      this.writeSessionStorage('transaction', this.t);
    };

    // Load semua field yang tersedia dari SessionStorage (yang tidak ada di-skip)
    private getSessionStorage = (): void => {
      if (typeof window === 'undefined' || typeof sessionStorage === 'undefined') {
        return;
      }

      const readJson = <T>(key: string): T | undefined => {
        const raw = sessionStorage.getItem(key);
        if (raw === null || raw === '') return undefined;
        try {
          return JSON.parse(raw) as T;
        } catch {
          return undefined;
        }
      };

      const readRecord = <TData, TModel>(
        key: string,
        Factory: new (data?: Partial<TData>) => TModel,
      ): Record<string, TModel> | undefined => {
        const parsed = readJson<Record<string, Partial<TData>>>(key);
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
          return undefined;
        }

        const map: Record<string, TModel> = {};
        for (const [k, item] of Object.entries(parsed)) {
          if (item && typeof item === 'object') {
            map[k] = new Factory(item);
          }
        }
        return map;
      };

      const u = readJson<Partial<PgModels.UsersData>>('users');
      if (u !== undefined) this.u = new PgModels.Users(u);

      const as = readJson<Partial<PgModels.AuthSessionData>>('auth_session');
      if (as !== undefined) this.as = new PgModels.AuthSession(as);

      const uac = readJson<Partial<PgModels.UserAICredentialData>>('user_ai_credential');
      if (uac !== undefined) this.uac = new PgModels.UserAICredential(uac);

      const bs = readJson<Partial<PgModels.BotSessionData>>('bot_session');
      if (bs !== undefined) this.bs = new PgModels.BotSession(bs);

      const cl = readJson<Partial<PgModels.ConsentLogData>>('consent_log');
      if (cl !== undefined) this.cl = new PgModels.ConsentLog(cl);

      const ump = readJson<Partial<PgModels.UserModelPreferenceData>>('user_model_preference');
      if (ump !== undefined) this.ump = new PgModels.UserModelPreference(ump);

      const ucp = readJson<Partial<PgModels.UserConstraintPromptData>>('user_constraint_prompt');
      if (ucp !== undefined) this.ucp = new PgModels.UserConstraintPrompt(ucp);

      const us = readJson<Partial<PgModels.UserSettingsData>>('user_settings');
      if (us !== undefined) this.us = new PgModels.UserSettings(us);

      const upct = readRecord<PgModels.UserPreferredChatTypeData, PgModels.UserPreferredChatType>(
        'user_preferred_chat_type',
        PgModels.UserPreferredChatType,
      );
      if (upct !== undefined) this.upct = upct;

      const uprt = readRecord<
        PgModels.UserPreferredRelationTypeData,
        PgModels.UserPreferredRelationType
      >('user_preferred_relation_type', PgModels.UserPreferredRelationType);
      if (uprt !== undefined) this.uprt = uprt;

      const pre = readRecord<
        PgModels.PrivacyRelationExclusionData,
        PgModels.PrivacyRelationExclusion
      >('privacy_relation_exclusion', PgModels.PrivacyRelationExclusion);
      if (pre !== undefined) this.pre = pre;

      const ce = readRecord<PgModels.ChatEntitiesData, PgModels.ChatEntities>(
        'chat_entities',
        PgModels.ChatEntities,
      );
      if (ce !== undefined) this.ce = ce;

      const sc = readRecord<PgModels.ScheduledChatData, PgModels.ScheduledChat>(
        'scheduled_chat',
        PgModels.ScheduledChat,
      );
      if (sc !== undefined) this.sc = sc;

      const t = readRecord<PgModels.TransactionData, PgModels.Transaction>(
        'transaction',
        PgModels.Transaction,
      );
      if (t !== undefined) this.t = t;
    };

    // Users (Single)
    GetUsers = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.Users({ id: userId });
      const status = await req.Get(fetchFn);
      if (status === 200) {
        this.u = req.id !== null ? req : null;
        this.setUsersToSessionStorage();
      }
      return status;
    };

    UpdateUsers = async (
      data: Partial<PgModels.UsersData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.Users(data);
      if (d.id === null || d.id === '') {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = this.u ?? new PgModels.Users();
      if (data.id !== null && data.id !== undefined) next.id = data.id;
      if (data.email !== null && data.email !== undefined) next.email = data.email;
      if (data.password_hash !== null && data.password_hash !== undefined)
        next.password_hash = data.password_hash;
      if (data.display_name !== null && data.display_name !== undefined)
        next.display_name = data.display_name;
      if (data.phone_number !== null && data.phone_number !== undefined)
        next.phone_number = data.phone_number;
      if (data.created_at !== null && data.created_at !== undefined)
        next.created_at = data.created_at;
      if (data.updated_at !== null && data.updated_at !== undefined)
        next.updated_at = data.updated_at;

      this.u = next;
      this.setUsersToSessionStorage();
      return res;
    };

    DeleteUsers = async (
      data: Partial<PgModels.UsersData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.Users(data);
      if (d.id === null || d.id === '') {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.u?.id === d.id) {
        this.Reset();
      }

      return res;
    };

    // AuthSession (Single)
    GetAuthSession = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.AuthSession({ user_id: userId });
      const status = await req.Get(fetchFn);
      if (status === 200) {
        this.as = req.id !== null ? req : null;
        this.setAuthSessionToSessionStorage();
      }
      return status;
    };

    UpdateAuthSession = async (
      data: Partial<PgModels.AuthSessionData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.AuthSession(data);
      if (d.id === null || d.id === '') {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = this.as ?? new PgModels.AuthSession();
      if (data.id !== null && data.id !== undefined) next.id = data.id;
      if (data.user_id !== null && data.user_id !== undefined) next.user_id = data.user_id;
      if (data.ip_address !== null && data.ip_address !== undefined)
        next.ip_address = data.ip_address;
      if (data.revoked_at !== null && data.revoked_at !== undefined)
        next.revoked_at = data.revoked_at;
      if (data.created_at !== null && data.created_at !== undefined)
        next.created_at = data.created_at;

      this.as = next;
      this.setAuthSessionToSessionStorage();
      return res;
    };

    DeleteAuthSession = async (
      data: Partial<PgModels.AuthSessionData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.AuthSession(data);
      if (d.id === null || d.id === '') {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.as?.id === d.id) {
        this.as = null;
        this.setAuthSessionToSessionStorage();
      }

      return res;
    };

    CreateAuthSession = async (
      data: Partial<PgModels.AuthSessionData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.AuthSession(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      this.as = d;
      this.setAuthSessionToSessionStorage();
      return res;
    };

    // UserAICredential (Single)
    GetUserAICredential = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.UserAICredential({ user_id: userId });
      const status = await req.Get(fetchFn);
      if (status === 200) {
        this.uac = req.user_id !== null ? req : null;
        this.setUserAICredentialToSessionStorage();
      }
      return status;
    };

    UpdateUserAICredential = async (
      data: Partial<PgModels.UserAICredentialData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserAICredential(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = this.uac ?? new PgModels.UserAICredential();
      if (data.user_id !== null && data.user_id !== undefined) next.user_id = data.user_id;
      if (data.gemini_api_key_enc !== null && data.gemini_api_key_enc !== undefined)
        next.gemini_api_key_enc = data.gemini_api_key_enc;
      if (data.tier !== null && data.tier !== undefined) next.tier = data.tier;
      if (data.updated_at !== null && data.updated_at !== undefined)
        next.updated_at = data.updated_at;

      this.uac = next;
      this.setUserAICredentialToSessionStorage();
      return res;
    };

    DeleteUserAICredential = async (
      data: Partial<PgModels.UserAICredentialData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserAICredential(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.uac?.user_id === d.user_id) {
        this.uac = null;
        this.setUserAICredentialToSessionStorage();
      }

      return res;
    };

    CreateUserAICredential = async (
      data: Partial<PgModels.UserAICredentialData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserAICredential(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      this.uac = d;
      this.setUserAICredentialToSessionStorage();
      return res;
    };

    // BotSession (Single)
    GetBotSession = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.BotSession({ user_id: userId, status: ModelsEnums.BotPaired });
      const status = await req.Get(fetchFn);
      if (status === 200) {
        this.bs = req.id !== null ? req : null;
        this.setBotSessionToSessionStorage();
      }
      return status;
    };

    UpdateBotSession = async (
      data: Partial<PgModels.BotSessionData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.BotSession(data);
      if (d.id === null || d.id === '') {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = this.bs ?? new PgModels.BotSession();
      if (data.id !== null && data.id !== undefined) next.id = data.id;
      if (data.user_id !== null && data.user_id !== undefined) next.user_id = data.user_id;
      if (data.phone_number !== null && data.phone_number !== undefined)
        next.phone_number = data.phone_number;
      if (data.status !== null && data.status !== undefined) next.status = data.status;
      if (data.pairing_requested_at !== null && data.pairing_requested_at !== undefined)
        next.pairing_requested_at = data.pairing_requested_at;
      if (data.paired_at !== null && data.paired_at !== undefined) next.paired_at = data.paired_at;
      if (data.ended_at !== null && data.ended_at !== undefined) next.ended_at = data.ended_at;
      if (data.created_at !== null && data.created_at !== undefined)
        next.created_at = data.created_at;

      this.bs = next;
      this.setBotSessionToSessionStorage();
      return res;
    };

    DeleteBotSession = async (
      data: Partial<PgModels.BotSessionData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.BotSession(data);
      if (d.id === null || d.id === '') {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.bs?.id === d.id) {
        this.bs = null;
        this.setBotSessionToSessionStorage();
      }

      return res;
    };

    CreateBotSession = async (
      data: Partial<PgModels.BotSessionData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.BotSession(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      this.bs = d;
      this.setBotSessionToSessionStorage();
      return res;
    };

    // ConsentLog (Single)
    GetConsentLog = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.ConsentLog({ user_id: userId });
      const status = await req.Get(fetchFn);
      if (status === 200) {
        this.cl = req.id !== null ? req : null;
        this.setConsentLogToSessionStorage();
      }
      return status;
    };

    UpdateConsentLog = async (
      data: Partial<PgModels.ConsentLogData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ConsentLog(data);
      if (d.id === null) {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = this.cl ?? new PgModels.ConsentLog();
      if (data.id !== null && data.id !== undefined) next.id = data.id;
      if (data.user_id !== null && data.user_id !== undefined) next.user_id = data.user_id;
      if (data.granted !== null && data.granted !== undefined) next.granted = data.granted;
      if (data.changed_at !== null && data.changed_at !== undefined)
        next.changed_at = data.changed_at;
      if (data.ip_address !== null && data.ip_address !== undefined)
        next.ip_address = data.ip_address;

      this.cl = next;
      this.setConsentLogToSessionStorage();
      return res;
    };

    DeleteConsentLog = async (
      data: Partial<PgModels.ConsentLogData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ConsentLog(data);
      if (d.id === null) {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.cl?.id === d.id) {
        this.cl = null;
        this.setConsentLogToSessionStorage();
      }

      return res;
    };

    CreateConsentLog = async (
      data: Partial<PgModels.ConsentLogData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ConsentLog(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      await d.Get(fetchFn);
      this.cl = d;
      this.setConsentLogToSessionStorage();
      return res;
    };

    // UserModelPreference (Single)
    GetUserModelPreference = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.UserModelPreference({ user_id: userId });
      const status = await req.Get(fetchFn);
      if (status === 200) {
        this.ump = req.user_id !== null ? req : null;
        this.setUserModelPreferenceToSessionStorage();
      }
      return status;
    };

    UpdateUserModelPreference = async (
      data: Partial<PgModels.UserModelPreferenceData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserModelPreference(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = this.ump ?? new PgModels.UserModelPreference();
      if (data.user_id !== null && data.user_id !== undefined) next.user_id = data.user_id;
      if (data.text_analyze !== null && data.text_analyze !== undefined)
        next.text_analyze = data.text_analyze;
      if (data.media_analyze !== null && data.media_analyze !== undefined)
        next.media_analyze = data.media_analyze;
      if (data.summarize_analyze !== null && data.summarize_analyze !== undefined)
        next.summarize_analyze = data.summarize_analyze;
      if (data.respond_chat !== null && data.respond_chat !== undefined)
        next.respond_chat = data.respond_chat;
      if (data.contact_analyze !== null && data.contact_analyze !== undefined)
        next.contact_analyze = data.contact_analyze;
      if (data.updated_at !== null && data.updated_at !== undefined)
        next.updated_at = data.updated_at;

      this.ump = next;
      this.setUserModelPreferenceToSessionStorage();
      return res;
    };

    DeleteUserModelPreference = async (
      data: Partial<PgModels.UserModelPreferenceData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserModelPreference(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.ump?.user_id === d.user_id) {
        this.ump = null;
        this.setUserModelPreferenceToSessionStorage();
      }

      return res;
    };

    CreateUserModelPreference = async (
      data: Partial<PgModels.UserModelPreferenceData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserModelPreference(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      this.ump = d;
      this.setUserModelPreferenceToSessionStorage();
      return res;
    };

    // UserConstraintPrompt (Single)
    GetUserConstraintPrompt = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.UserConstraintPrompt({ user_id: userId });
      const status = await req.Get(fetchFn);
      if (status === 200) {
        this.ucp = req.user_id !== null ? req : null;
        this.setUserConstraintPromptToSessionStorage();
      }
      return status;
    };

    UpdateUserConstraintPrompt = async (
      data: Partial<PgModels.UserConstraintPromptData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserConstraintPrompt(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = this.ucp ?? new PgModels.UserConstraintPrompt();
      if (data.user_id !== null && data.user_id !== undefined) next.user_id = data.user_id;
      if (data.threat_level_prompt !== null && data.threat_level_prompt !== undefined)
        next.threat_level_prompt = data.threat_level_prompt;
      if (data.chat_type_prompt !== null && data.chat_type_prompt !== undefined)
        next.chat_type_prompt = data.chat_type_prompt;
      if (data.transaction_prompt !== null && data.transaction_prompt !== undefined)
        next.transaction_prompt = data.transaction_prompt;
      if (data.updated_at !== null && data.updated_at !== undefined)
        next.updated_at = data.updated_at;

      this.ucp = next;
      this.setUserConstraintPromptToSessionStorage();
      return res;
    };

    DeleteUserConstraintPrompt = async (
      data: Partial<PgModels.UserConstraintPromptData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserConstraintPrompt(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.ucp?.user_id === d.user_id) {
        this.ucp = null;
        this.setUserConstraintPromptToSessionStorage();
      }

      return res;
    };

    CreateUserConstraintPrompt = async (
      data: Partial<PgModels.UserConstraintPromptData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserConstraintPrompt(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      this.ucp = d;
      this.setUserConstraintPromptToSessionStorage();
      return res;
    };

    // UserSettings (Single)
    GetUserSettings = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.UserSettings({ user_id: userId });
      const status = await req.Get(fetchFn);
      if (status === 200) {
        this.us = req.user_id !== null ? req : null;
        this.setUserSettingsToSessionStorage();
      }
      return status;
    };

    UpdateUserSettings = async (
      data: Partial<PgModels.UserSettingsData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserSettings(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = this.us ?? new PgModels.UserSettings();
      if (data.user_id !== null && data.user_id !== undefined) next.user_id = data.user_id;
      if (data.capture_images !== null && data.capture_images !== undefined)
        next.capture_images = data.capture_images;
      if (data.capture_documents !== null && data.capture_documents !== undefined)
        next.capture_documents = data.capture_documents;
      if (data.capture_audio !== null && data.capture_audio !== undefined)
        next.capture_audio = data.capture_audio;
      if (data.capture_video !== null && data.capture_video !== undefined)
        next.capture_video = data.capture_video;
      if (data.track_transactions !== null && data.track_transactions !== undefined)
        next.track_transactions = data.track_transactions;
      if (data.monitoring_type !== null && data.monitoring_type !== undefined)
        next.monitoring_type = data.monitoring_type;
      if (data.reply_when_online !== null && data.reply_when_online !== undefined)
        next.reply_when_online = data.reply_when_online;
      if (data.auto_reply_enabled !== null && data.auto_reply_enabled !== undefined)
        next.auto_reply_enabled = data.auto_reply_enabled;
      if (data.idle_persona_description !== null && data.idle_persona_description !== undefined)
        next.idle_persona_description = data.idle_persona_description;
      if (data.idle_persona_style !== null && data.idle_persona_style !== undefined)
        next.idle_persona_style = data.idle_persona_style;
      if (data.idle_persona_boundaries !== null && data.idle_persona_boundaries !== undefined)
        next.idle_persona_boundaries = data.idle_persona_boundaries;
      if (data.threat_sensitivity !== null && data.threat_sensitivity !== undefined)
        next.threat_sensitivity = data.threat_sensitivity;
      if (data.dashboard_preferences !== null && data.dashboard_preferences !== undefined)
        next.dashboard_preferences = data.dashboard_preferences;
      if (data.created_at !== null && data.created_at !== undefined)
        next.created_at = data.created_at;
      if (data.updated_at !== null && data.updated_at !== undefined)
        next.updated_at = data.updated_at;

      this.us = next;
      this.setUserSettingsToSessionStorage();
      return res;
    };

    DeleteUserSettings = async (
      data: Partial<PgModels.UserSettingsData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserSettings(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.us?.user_id === d.user_id) {
        this.us = null;
        this.setUserSettingsToSessionStorage();
      }

      return res;
    };

    CreateUserSettings = async (
      data: Partial<PgModels.UserSettingsData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserSettings(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      this.us = d;
      this.setUserSettingsToSessionStorage();
      return res;
    };

    // UserPreferredChatType (Record, key: chat_type)
    GetUserPreferredChatType = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const { status, out } = await PgModels.UserPreferredChatType.GetMany(
        0,
        { user_id: userId },
        fetchFn,
      );
      if (status === 200) {
        const map: Record<string, PgModels.UserPreferredChatType> = {};
        for (const item of out) {
          if (item.chat_type !== null && item.chat_type !== undefined && item.chat_type !== '') {
            map[item.chat_type] = new PgModels.UserPreferredChatType(item);
          }
        }
        this.upct = map;
        this.setUserPreferredChatTypeToSessionStorage();
      }
      return status;
    };

    UpdateUserPreferredChatType = async (
      data: Partial<PgModels.UserPreferredChatTypeData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const key = data.chat_type;
      if (key === null || key === undefined || key === '') {
        return 400;
      }

      const d = new PgModels.UserPreferredChatType(data);
      if (d.id === null && (d.user_id === null || d.user_id === '')) {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const current = this.upct ?? {};
      const existing = Object.prototype.hasOwnProperty.call(current, key)
        ? current[key]
        : undefined;
      const next = existing ?? new PgModels.UserPreferredChatType({ chat_type: key });

      if (data.id !== null && data.id !== undefined) next.id = data.id;
      if (data.user_id !== null && data.user_id !== undefined) next.user_id = data.user_id;
      if (data.weight !== null && data.weight !== undefined) next.weight = data.weight;
      if (data.updated_at !== null && data.updated_at !== undefined)
        next.updated_at = data.updated_at;

      this.upct = { ...current, [key]: next };
      this.setUserPreferredChatTypeToSessionStorage();
      return res;
    };

    DeleteUserPreferredChatType = async (
      data: Partial<PgModels.UserPreferredChatTypeData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const key = data.chat_type;
      if (key === null || key === undefined || key === '') {
        return 400;
      }

      const d = new PgModels.UserPreferredChatType(data);
      if (d.id === null && (d.user_id === null || d.user_id === '')) {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.upct !== null && Object.prototype.hasOwnProperty.call(this.upct, key)) {
        const updated = { ...this.upct };
        delete updated[key];
        this.upct = updated;
        this.setUserPreferredChatTypeToSessionStorage();
      }

      return res;
    };

    CreateUserPreferredChatType = async (
      data: Partial<PgModels.UserPreferredChatTypeData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const key = data.chat_type;
      if (key === null || key === undefined || key === '') {
        return 400;
      }

      const d = new PgModels.UserPreferredChatType(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      const req = new PgModels.UserPreferredChatType({ user_id: d.user_id, chat_type: key });
      const getStatus = await req.Get(fetchFn);
      const saved = getStatus === 200 && req.chat_type !== null ? req : d;

      const current = this.upct ?? {};
      this.upct = { ...current, [key]: saved };
      this.setUserPreferredChatTypeToSessionStorage();
      return res;
    };

    // UserPreferredRelationType (Record, key: relation_type)
    GetUserPreferredRelationType = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const { status, out } = await PgModels.UserPreferredRelationType.GetMany(
        0,
        { user_id: userId },
        fetchFn,
      );
      if (status === 200) {
        const map: Record<string, PgModels.UserPreferredRelationType> = {};
        for (const item of out) {
          if (
            item.relation_type !== null &&
            item.relation_type !== undefined &&
            item.relation_type !== ''
          ) {
            map[item.relation_type] = new PgModels.UserPreferredRelationType(item);
          }
        }
        this.uprt = map;
        this.setUserPreferredRelationTypeToSessionStorage();
      }
      return status;
    };

    UpdateUserPreferredRelationType = async (
      data: Partial<PgModels.UserPreferredRelationTypeData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const key = data.relation_type;
      if (key === null || key === undefined || key === '') {
        return 400;
      }

      const d = new PgModels.UserPreferredRelationType(data);
      if (d.id === null && (d.user_id === null || d.user_id === '')) {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const current = this.uprt ?? {};
      const existing = Object.prototype.hasOwnProperty.call(current, key)
        ? current[key]
        : undefined;
      const next = existing ?? new PgModels.UserPreferredRelationType({ relation_type: key });

      if (data.id !== null && data.id !== undefined) next.id = data.id;
      if (data.user_id !== null && data.user_id !== undefined) next.user_id = data.user_id;
      if (data.weight !== null && data.weight !== undefined) next.weight = data.weight;
      if (data.updated_at !== null && data.updated_at !== undefined)
        next.updated_at = data.updated_at;

      this.uprt = { ...current, [key]: next };
      this.setUserPreferredRelationTypeToSessionStorage();
      return res;
    };

    DeleteUserPreferredRelationType = async (
      data: Partial<PgModels.UserPreferredRelationTypeData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const key = data.relation_type;
      if (key === null || key === undefined || key === '') {
        return 400;
      }

      const d = new PgModels.UserPreferredRelationType(data);
      if (d.id === null && (d.user_id === null || d.user_id === '')) {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.uprt !== null && Object.prototype.hasOwnProperty.call(this.uprt, key)) {
        const updated = { ...this.uprt };
        delete updated[key];
        this.uprt = updated;
        this.setUserPreferredRelationTypeToSessionStorage();
      }

      return res;
    };

    CreateUserPreferredRelationType = async (
      data: Partial<PgModels.UserPreferredRelationTypeData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const key = data.relation_type;
      if (key === null || key === undefined || key === '') {
        return 400;
      }

      const d = new PgModels.UserPreferredRelationType(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      const req = new PgModels.UserPreferredRelationType({
        user_id: d.user_id,
        relation_type: key,
      });
      const getStatus = await req.Get(fetchFn);
      const saved = getStatus === 200 && req.relation_type !== null ? req : d;

      const current = this.uprt ?? {};
      this.uprt = { ...current, [key]: saved };
      this.setUserPreferredRelationTypeToSessionStorage();
      return res;
    };

    // PrivacyRelationExclusion (Record, key: relation)
    GetPrivacyRelationExclusion = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const { status, out } = await PgModels.PrivacyRelationExclusion.GetMany(
        0,
        { user_id: userId },
        fetchFn,
      );
      if (status === 200) {
        const map: Record<string, PgModels.PrivacyRelationExclusion> = {};
        for (const item of out) {
          if (item.relation !== null && item.relation !== undefined && item.relation !== '') {
            map[item.relation] = new PgModels.PrivacyRelationExclusion(item);
          }
        }
        this.pre = map;
        this.setPrivacyRelationExclusionToSessionStorage();
      }
      return status;
    };

    UpdatePrivacyRelationExclusion = async (
      data: Partial<PgModels.PrivacyRelationExclusionData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const key = data.relation;
      if (key === null || key === undefined || key === '') {
        return 400;
      }

      const d = new PgModels.PrivacyRelationExclusion(data);
      if (d.id === null && (d.user_id === null || d.user_id === '')) {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const current = this.pre ?? {};
      const existing = Object.prototype.hasOwnProperty.call(current, key)
        ? current[key]
        : undefined;
      const next = existing ?? new PgModels.PrivacyRelationExclusion({ relation: key });

      if (data.id !== null && data.id !== undefined) next.id = data.id;
      if (data.user_id !== null && data.user_id !== undefined) next.user_id = data.user_id;
      if (data.created_at !== null && data.created_at !== undefined)
        next.created_at = data.created_at;

      this.pre = { ...current, [key]: next };
      this.setPrivacyRelationExclusionToSessionStorage();
      return res;
    };

    DeletePrivacyRelationExclusion = async (
      data: Partial<PgModels.PrivacyRelationExclusionData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const key = data.relation;
      if (key === null || key === undefined || key === '') {
        return 400;
      }

      const d = new PgModels.PrivacyRelationExclusion(data);
      if (d.id === null && (d.user_id === null || d.user_id === '')) {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.pre !== null && Object.prototype.hasOwnProperty.call(this.pre, key)) {
        const updated = { ...this.pre };
        delete updated[key];
        this.pre = updated;
        this.setPrivacyRelationExclusionToSessionStorage();
      }

      return res;
    };

    CreatePrivacyRelationExclusion = async (
      data: Partial<PgModels.PrivacyRelationExclusionData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const key = data.relation;
      if (key === null || key === undefined || key === '') {
        return 400;
      }

      const d = new PgModels.PrivacyRelationExclusion(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      const req = new PgModels.PrivacyRelationExclusion({ user_id: d.user_id, relation: key });
      const getStatus = await req.Get(fetchFn);
      const saved = getStatus === 200 && req.relation !== null ? req : d;

      const current = this.pre ?? {};
      this.pre = { ...current, [key]: saved };
      this.setPrivacyRelationExclusionToSessionStorage();
      return res;
    };

    // ChatEntities (Record, key: id)
    GetChatEntities = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const { status, out } = await PgModels.ChatEntities.GetMany(0, { user_id: userId }, fetchFn);
      if (status === 200) {
        const map: Record<string, PgModels.ChatEntities> = {};
        for (const item of out) {
          if (item.id !== null && item.id !== undefined && item.id !== '') {
            map[item.id] = new PgModels.ChatEntities(item);
          }
        }
        this.ce = map;
        this.setChatEntitiesToSessionStorage();
      }
      return status;
    };

    UpdateChatEntities = async (
      data: Partial<PgModels.ChatEntitiesData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ChatEntities(data);
      const key = d.id;
      if (key === null || key === '') {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const current = this.ce ?? {};
      const existing = Object.prototype.hasOwnProperty.call(current, key)
        ? current[key]
        : undefined;
      const next = existing ?? new PgModels.ChatEntities({ id: key });

      if (data.user_id !== null && data.user_id !== undefined) next.user_id = data.user_id;
      if (data.wa_jid !== null && data.wa_jid !== undefined) next.wa_jid = data.wa_jid;
      if (data.kind !== null && data.kind !== undefined) next.kind = data.kind;
      if (data.display_name !== null && data.display_name !== undefined)
        next.display_name = data.display_name;
      if (data.relation !== null && data.relation !== undefined) next.relation = data.relation;
      if (data.classified_at !== null && data.classified_at !== undefined)
        next.classified_at = data.classified_at;
      if (data.classified_by !== null && data.classified_by !== undefined)
        next.classified_by = data.classified_by;
      if (data.nomor !== null && data.nomor !== undefined) next.nomor = data.nomor;
      if (data.awasi !== null && data.awasi !== undefined) next.awasi = data.awasi;
      if (data.created_at !== null && data.created_at !== undefined)
        next.created_at = data.created_at;
      if (data.updated_at !== null && data.updated_at !== undefined)
        next.updated_at = data.updated_at;

      this.ce = { ...current, [key]: next };
      this.setChatEntitiesToSessionStorage();
      return res;
    };

    DeleteChatEntities = async (
      data: Partial<PgModels.ChatEntitiesData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ChatEntities(data);
      const key = d.id;
      if (key === null || key === '') {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.ce !== null && Object.prototype.hasOwnProperty.call(this.ce, key)) {
        const updated = { ...this.ce };
        delete updated[key];
        this.ce = updated;
        this.setChatEntitiesToSessionStorage();
      }

      return res;
    };

    CreateChatEntities = async (
      data: Partial<PgModels.ChatEntitiesData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ChatEntities(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      const key = d.id;
      if (key !== null && key !== '') {
        const current = this.ce ?? {};
        this.ce = { ...current, [key]: d };
        this.setChatEntitiesToSessionStorage();
      }

      return res;
    };

    // ScheduledChat (Record, key: id)
    GetScheduledChat = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const { status, out } = await PgModels.ScheduledChat.GetMany(0, { user_id: userId }, fetchFn);
      if (status === 200) {
        const map: Record<string, PgModels.ScheduledChat> = {};
        for (const item of out) {
          if (item.id !== null && item.id !== undefined && item.id !== '') {
            map[item.id] = new PgModels.ScheduledChat(item);
          }
        }
        this.sc = map;
        this.setScheduledChatToSessionStorage();
      }
      return status;
    };

    UpdateScheduledChat = async (
      data: Partial<PgModels.ScheduledChatData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ScheduledChat(data);
      const key = d.id;
      if (key === null || key === '') {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const current = this.sc ?? {};
      const existing = Object.prototype.hasOwnProperty.call(current, key)
        ? current[key]
        : undefined;
      const next = existing ?? new PgModels.ScheduledChat({ id: key });

      if (data.user_id !== null && data.user_id !== undefined) next.user_id = data.user_id;
      if (data.target_jid !== null && data.target_jid !== undefined)
        next.target_jid = data.target_jid;
      if (data.target_kind !== null && data.target_kind !== undefined)
        next.target_kind = data.target_kind;
      if (data.message_text !== null && data.message_text !== undefined)
        next.message_text = data.message_text;
      if (data.scheduled_at !== null && data.scheduled_at !== undefined)
        next.scheduled_at = data.scheduled_at;
      if (data.hari !== null && data.hari !== undefined) next.hari = data.hari;
      if (data.last_taked_at !== null && data.last_taked_at !== undefined)
        next.last_taked_at = data.last_taked_at;
      if (data.nomor !== null && data.nomor !== undefined) next.nomor = data.nomor;
      if (data.display_name !== null && data.display_name !== undefined)
        next.display_name = data.display_name;
      if (data.relation !== null && data.relation !== undefined) next.relation = data.relation;
      if (data.created_at !== null && data.created_at !== undefined)
        next.created_at = data.created_at;
      if (data.updated_at !== null && data.updated_at !== undefined)
        next.updated_at = data.updated_at;

      this.sc = { ...current, [key]: next };
      this.setScheduledChatToSessionStorage();
      return res;
    };

    DeleteScheduledChat = async (
      data: Partial<PgModels.ScheduledChatData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ScheduledChat(data);
      const key = d.id;
      if (key === null || key === '') {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.sc !== null && Object.prototype.hasOwnProperty.call(this.sc, key)) {
        const updated = { ...this.sc };
        delete updated[key];
        this.sc = updated;
        this.setScheduledChatToSessionStorage();
      }

      return res;
    };

    CreateScheduledChat = async (
      data: Partial<PgModels.ScheduledChatData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ScheduledChat(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      const key = d.id;
      if (key !== null && key !== '') {
        const current = this.sc ?? {};
        this.sc = { ...current, [key]: d };
        this.setScheduledChatToSessionStorage();
      }

      return res;
    };

    // Transaction (Record, key: id)
    GetTransaction = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const { status, out } = await PgModels.Transaction.GetMany(0, { user_id: userId }, fetchFn);
      if (status === 200) {
        const map: Record<string, PgModels.Transaction> = {};
        for (const item of out) {
          if (item.id !== null && item.id !== undefined && item.id !== '') {
            map[item.id] = new PgModels.Transaction(item);
          }
        }
        this.t = map;
        this.setTransactionToSessionStorage();
      }
      return status;
    };

    UpdateTransaction = async (
      data: Partial<PgModels.TransactionData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.Transaction(data);
      const key = d.id;
      if (key === null || key === '') {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const current = this.t ?? {};
      const existing = Object.prototype.hasOwnProperty.call(current, key)
        ? current[key]
        : undefined;
      const next = existing ?? new PgModels.Transaction({ id: key });

      if (data.user_id !== null && data.user_id !== undefined) next.user_id = data.user_id;
      if (data.type !== null && data.type !== undefined) next.type = data.type;
      if (data.amount !== null && data.amount !== undefined) next.amount = data.amount;
      if (data.currency !== null && data.currency !== undefined) next.currency = data.currency;
      if (data.transaction_date !== null && data.transaction_date !== undefined)
        next.transaction_date = data.transaction_date;
      if (data.counterparty !== null && data.counterparty !== undefined)
        next.counterparty = data.counterparty;
      if (data.description !== null && data.description !== undefined)
        next.description = data.description;
      if (data.source_message_id !== null && data.source_message_id !== undefined)
        next.source_message_id = data.source_message_id;
      if (data.source_media_id !== null && data.source_media_id !== undefined)
        next.source_media_id = data.source_media_id;
      if (data.created_at !== null && data.created_at !== undefined)
        next.created_at = data.created_at;
      if (data.updated_at !== null && data.updated_at !== undefined)
        next.updated_at = data.updated_at;

      this.t = { ...current, [key]: next };
      this.setTransactionToSessionStorage();
      return res;
    };

    DeleteTransaction = async (
      data: Partial<PgModels.TransactionData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.Transaction(data);
      const key = d.id;
      if (key === null || key === '') {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.t !== null && Object.prototype.hasOwnProperty.call(this.t, key)) {
        const updated = { ...this.t };
        delete updated[key];
        this.t = updated;
        this.setTransactionToSessionStorage();
      }

      return res;
    };

    CreateTransaction = async (
      data: Partial<PgModels.TransactionData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.Transaction(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      const key = d.id;
      if (key !== null && key !== '') {
        const current = this.t ?? {};
        this.t = { ...current, [key]: d };
        this.setTransactionToSessionStorage();
      }

      return res;
    };

    // GetAll -> Ambil semua attribute lalu assign ke instance ini sendiri
    GetAll = async (user: PgModels.Users, fetchFn: typeof fetch = fetch): Promise<void> => {
      this.u = user;
      this.setUsersToSessionStorage();
      await Promise.all([
        this.GetUserAICredential(fetchFn),
        this.GetBotSession(fetchFn),
        this.GetConsentLog(fetchFn),
        this.GetUserModelPreference(fetchFn),
        this.GetUserConstraintPrompt(fetchFn),
        this.GetUserSettings(fetchFn),
        this.GetUserPreferredChatType(fetchFn),
        this.GetUserPreferredRelationType(fetchFn),
        this.GetPrivacyRelationExclusion(fetchFn),
        this.GetChatEntities(fetchFn),
        this.GetScheduledChat(fetchFn),
        this.GetTransaction(fetchFn),
        mc.Get(this.u.id, 0, fetchFn),
      ]);
    };

    // Auth (instance methods, AuthLogin langsung memuat semua data)
    AuthRegis = async (
      email: string,
      pass: string,
      displayName?: string,
      phoneNumber?: string,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const cleanEmail = typeof email === 'string' ? email.trim() : '';
      if (!Helper.isValidEmail(cleanEmail)) {
        return 400;
      }

      const req = new PgModels.Users({
        email: cleanEmail,
        password_hash: pass,
        display_name: displayName ?? null,
        phone_number: phoneNumber ?? null,
      });

      return await req.Post(fetchFn);
    };

    AuthLogin = async (
      email: string,
      pass: string,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const cleanEmail = typeof email === 'string' ? email.trim() : '';
      if (!Helper.isValidEmail(cleanEmail)) {
        return 400;
      }

      const ph = await Helper.HashPasswordDeterministic(pass, ConfigCache.ServerHashKey);

      const req = new PgModels.Users({
        email: cleanEmail,
        password_hash: ph,
      });

      const status = await req.Get(fetchFn);
      if (status !== 200 || req.id === null) {
        return status === 200 ? 401 : status;
      }

      await this.GetAll(req, fetchFn);

      // Ambil IP publik client (fallback null jika gagal/timeout)
      let ipAddress: string | null = null;
      try {
        const ipRes = await fetchFn('https://api.ipify.org?format=json');
        if (ipRes.ok) {
          const ipJson = (await ipRes.json()) as { ip?: string };
          ipAddress = typeof ipJson.ip === 'string' && ipJson.ip.trim() !== '' ? ipJson.ip : null;
        }
      } catch {
        ipAddress = null;
      }

      await this.CreateAuthSession(
        {
          user_id: req.id,
          ip_address: ipAddress,
          revoked_at: null,
          created_at: new Date().toISOString(),
        },
        fetchFn,
      );

      return status;
    };

    AuthLogout = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      let status = 200;

      if (this.as?.id !== null && this.as?.id !== undefined && this.as.id !== '') {
        status = await this.UpdateAuthSession(
          {
            id: this.as.id,
            revoked_at: new Date().toISOString(),
          },
          fetchFn,
        );
      }

      this.Reset();
      return status;
    };

    Reset = (): void => {
      this.u = null;
      this.as = null;
      this.uac = null;
      this.bs = null;
      this.cl = null;
      this.ump = null;
      this.ucp = null;
      this.us = null;
      this.upct = null;
      this.uprt = null;
      this.pre = null;
      this.ce = null;
      this.sc = null;
      this.t = null;

      this.setUsersToSessionStorage();
      this.setAuthSessionToSessionStorage();
      this.setUserAICredentialToSessionStorage();
      this.setBotSessionToSessionStorage();
      this.setConsentLogToSessionStorage();
      this.setUserModelPreferenceToSessionStorage();
      this.setUserConstraintPromptToSessionStorage();
      this.setUserSettingsToSessionStorage();
      this.setUserPreferredChatTypeToSessionStorage();
      this.setUserPreferredRelationTypeToSessionStorage();
      this.setPrivacyRelationExclusionToSessionStorage();
      this.setChatEntitiesToSessionStorage();
      this.setScheduledChatToSessionStorage();
      this.setTransactionToSessionStorage();
    };
  }

  export class MessageDataState {
    // Key: id message
    messages = $state<Record<string, MsModels.Message> | null>(null);

    constructor(init?: Partial<MessageDataState>) {
      this.messages = init?.messages === undefined ? null : init.messages;
    }

    static Init = (): MessageDataState => {
      const state = new MessageDataState();

      if (bws.isPaired()) {
        state.removeMessagesFromSessionStorage();

        const userId = uds.u?.id;
        if (userId) {
          void state.Get(userId, 0);
        }

        return state;
      }

      state.getSessionStorage();
      return state;
    };

    Reset = (): void => {
      this.messages = null;
      this.setMessagesToSessionStorage();
    };

    // Bandingkan instance reaktif dengan data plain secara deterministik (termasuk array media)
    private isSame = (existing: MsModels.Message, incoming: MsModels.MessageData): boolean => {
      return (
        JSON.stringify(existing.toJSON()) === JSON.stringify(MsModels.Message.ToPlain(incoming))
      );
    };

    // Ambil semua pesan (opsional filter userId & limit), lalu diff sebelum memperbarui state
    Get = async (
      userId?: string | null,
      limit: number = 0,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const filter: Partial<MsModels.MessageData> | null =
        userId !== undefined && userId !== null && userId !== '' ? { user_id: userId } : null;

      const { status, out } = await MsModels.Message.GetMany(limit, filter, fetchFn);
      if (status !== 200) {
        return status;
      }

      const current = this.messages;
      const next: Record<string, MsModels.Message> = current ? { ...current } : {};
      const seenIds = new Set<string>();
      const mediaTasks: Promise<void>[] = [];
      let hasChanges = current === null;

      for (const item of out) {
        if (item.id === null || item.id === undefined || item.id === '') {
          continue;
        }

        const key = item.id;
        seenIds.add(key);

        const existing =
          current && Object.prototype.hasOwnProperty.call(current, key) ? current[key] : undefined;

        if (existing === undefined) {
          next[key] = new MsModels.Message(item);
          hasChanges = true;
        } else if (!this.isSame(existing, item)) {
          existing.Assign(item);
          hasChanges = true;
        }

        if (item.has_media === true) {
          const ext = item.media?.[0]?.extension;
          if (ext !== null && ext !== undefined && ext !== '') {
            mediaTasks.push(
              (async () => {
                const media = new MioModels.Media({
                  user_id: item.user_id,
                  message_id: key,
                  category: Helper.GetMediaCategory(ext),
                  extension: ext,
                });

                const mediaStatus = await media.Get(fetchFn);
                if (mediaStatus === 200 && media.message_id !== null && media.message_id !== '') {
                  mdc.Set(media.toJSON());
                }
              })(),
            );
          }
        }
      }

      // Hapus pesan lokal yang sudah tidak ada di hasil fetch server
      if (current !== null) {
        for (const key of Object.keys(current)) {
          if (!seenIds.has(key)) {
            delete next[key];
            mdc.Delete(key);
            hasChanges = true;
          }
        }
      }

      if (hasChanges) {
        this.messages = next;
        this.setMessagesToSessionStorage();
      }

      if (mediaTasks.length > 0) {
        await Promise.all(mediaTasks);
      }

      return status;
    };

    // Ambil pesan berdasarkan chat_jid, lalu diff hanya pada scope chat_jid tersebut
    GetByChatJid = async (
      cj: string,
      userId?: string | null,
      limit: number = 0,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const cleanJid = typeof cj === 'string' ? cj.trim() : '';
      if (cleanJid === '') {
        return 400;
      }

      const filter: Partial<MsModels.MessageData> = {
        chat_jid: cleanJid,
        ...(userId !== undefined && userId !== null && userId !== '' ? { user_id: userId } : {}),
      };

      const { status, out } = await MsModels.Message.GetMany(limit, filter, fetchFn);
      if (status !== 200) {
        return status;
      }

      const current = this.messages;
      const next: Record<string, MsModels.Message> = current ? { ...current } : {};
      const seenIds = new Set<string>();
      const mediaTasks: Promise<void>[] = [];
      let hasChanges = current === null;

      for (const item of out) {
        if (item.id === null || item.id === undefined || item.id === '') {
          continue;
        }

        const key = item.id;
        seenIds.add(key);

        const existing =
          current && Object.prototype.hasOwnProperty.call(current, key) ? current[key] : undefined;

        if (existing === undefined) {
          next[key] = new MsModels.Message(item);
          hasChanges = true;
        } else if (!this.isSame(existing, item)) {
          existing.Assign(item);
          hasChanges = true;
        }

        if (item.has_media === true) {
          const ext = item.media?.[0]?.extension;
          if (ext !== null && ext !== undefined && ext !== '') {
            mediaTasks.push(
              (async () => {
                const media = new MioModels.Media({
                  user_id: item.user_id,
                  message_id: key,
                  category: Helper.GetMediaCategory(ext),
                  extension: ext,
                });

                const mediaStatus = await media.Get(fetchFn);
                if (mediaStatus === 200 && media.message_id !== null && media.message_id !== '') {
                  mdc.Set(media.toJSON());
                }
              })(),
            );
          }
        }
      }

      // Hapus pesan lokal milik chat_jid ini yang sudah tidak ada di server
      if (current !== null) {
        for (const [key, msg] of Object.entries(current)) {
          if (msg.chat_jid === cleanJid && !seenIds.has(key)) {
            delete next[key];
            mdc.Delete(key);
            hasChanges = true;
          }
        }
      }

      if (hasChanges) {
        this.messages = next;
        this.setMessagesToSessionStorage();
      }

      if (mediaTasks.length > 0) {
        await Promise.all(mediaTasks);
      }

      return status;
    };
    // Update 1 per 1 sesuai id (pessimistic update: patch berhasil baru ubah state)
    Update = async (
      data: Partial<MsModels.MessageData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new MsModels.Message(data);
      const key = d.id;
      if (key === null || key === '') {
        return 400;
      }

      const res = await d.Patch(fetchFn);
      if (res !== 200) {
        return res;
      }

      const current = this.messages ?? {};
      const existing = Object.prototype.hasOwnProperty.call(current, key)
        ? current[key]
        : undefined;
      const next = existing ?? new MsModels.Message({ id: key });

      if (data.user_id !== undefined) next.user_id = data.user_id;
      if (data.session_id !== undefined) next.session_id = data.session_id;
      if (data.chat_entities_id !== undefined) next.chat_entities_id = data.chat_entities_id;
      if (data.wa_message_id !== undefined) next.wa_message_id = data.wa_message_id;
      if (data.chat_jid !== undefined) next.chat_jid = data.chat_jid;
      if (data.chat_name !== undefined) next.chat_name = data.chat_name;
      if (data.sender_jid !== undefined) next.sender_jid = data.sender_jid;
      if (data.sender_name !== undefined) next.sender_name = data.sender_name;
      if (data.nomor !== undefined) next.nomor = data.nomor;
      if (data.is_from_me !== undefined) next.is_from_me = data.is_from_me;
      if (data.is_bot_reply !== undefined) next.is_bot_reply = data.is_bot_reply;
      if (data.productive_reason !== undefined) next.productive_reason = data.productive_reason;
      if (data.edited_at !== undefined) next.edited_at = data.edited_at;
      if (data.text !== undefined) next.text = data.text;
      if (data.kind !== undefined) next.kind = data.kind;
      if (data.relation !== undefined) next.relation = data.relation;
      if (data.chat_type !== undefined) next.chat_type = data.chat_type;
      if (data.urgency !== undefined) next.urgency = data.urgency;
      if (data.has_media !== undefined) next.has_media = data.has_media;
      if (data.media !== undefined) {
        next.media =
          data.media === null ? null : data.media.map((item) => new MsModels.MessageMedia(item));
      }
      if (data.transaction_id !== undefined) next.transaction_id = data.transaction_id;
      if (data.seen !== undefined) next.seen = data.seen;
      if (data.created_at !== undefined) next.created_at = data.created_at;

      this.messages = { ...current, [key]: next };
      this.setMessagesToSessionStorage();
      return res;
    };

    // Delete 1 per 1 sesuai id
    Delete = async (
      data: Partial<MsModels.MessageData>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new MsModels.Message(data);
      const key = d.id;
      if (key === null || key === '') {
        return 400;
      }

      const res = await d.Delete(fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.messages !== null && Object.prototype.hasOwnProperty.call(this.messages, key)) {
        const updated = { ...this.messages };
        delete updated[key];
        this.messages = updated;
        this.setMessagesToSessionStorage();
      }

      return res;
    };

    private writeSessionStorage = (key: string, value: unknown): void => {
      if (typeof window === 'undefined' || typeof sessionStorage === 'undefined') {
        return;
      }

      if (value === null || value === undefined) {
        sessionStorage.removeItem(key);
        return;
      }

      sessionStorage.setItem(key, JSON.stringify($state.snapshot(value)));
    };

    private removeMessagesFromSessionStorage = (): void => {
      this.writeSessionStorage('messages', null);
    };

    // Saat paired, hapus cache messages di sessionStorage karena update datang dari WebSocket
    private setMessagesToSessionStorage = (): void => {
      if (bws.isPaired()) {
        this.removeMessagesFromSessionStorage();
        return;
      }

      this.writeSessionStorage('messages', this.messages);
    };

    private getSessionStorage = (): void => {
      if (typeof window === 'undefined' || typeof sessionStorage === 'undefined') {
        return;
      }

      const raw = sessionStorage.getItem('messages');
      if (raw === null || raw === '') return;

      try {
        const parsed = JSON.parse(raw) as Record<string, Partial<MsModels.MessageData>>;
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
          return;
        }

        const map: Record<string, MsModels.Message> = {};
        for (const [key, item] of Object.entries(parsed)) {
          if (item && typeof item === 'object') {
            map[key] = new MsModels.Message(item);
          }
        }
        this.messages = map;
      } catch {
        return;
      }
    };
  }

  export class MediaDataState {
    // Key: message_id
    medias = $state<Record<string, MioModels.Media> | null>(null);

    private static readonly STORAGE_KEY = 'medias';

    constructor(init?: Partial<MediaDataState>) {
      this.medias = init?.medias === undefined ? null : init.medias;
    }

    static Init = (): MediaDataState => {
      const state = new MediaDataState();

      if (bws.isPaired()) {
        state.removeMediasFromLocalStorage();
        return state;
      }

      state.getLocalStorage();
      return state;
    };

    Reset = (): void => {
      this.medias = null;
      this.setMediasToLocalStorage();
    };

    private isSame = (
      existing: MioModels.Media,
      incoming: Partial<MioModels.MediaData>,
    ): boolean => {
      return (
        JSON.stringify(existing.toJSON()) ===
        JSON.stringify(MioModels.Media.ToPlain({ ...existing.toJSON(), ...incoming }))
      );
    };

    // Tambah atau perbarui 1 media berdasarkan message_id
    Set = (data: Partial<MioModels.MediaData>): void => {
      const key = data.message_id;
      if (key === null || key === undefined || key === '') {
        return;
      }

      const current = this.medias ?? {};
      const existing = Object.prototype.hasOwnProperty.call(current, key)
        ? current[key]
        : undefined;

      if (existing === undefined) {
        this.medias = { ...current, [key]: new MioModels.Media(data) };
        this.setMediasToLocalStorage();
        return;
      }

      if (!this.isSame(existing, data)) {
        if (data.user_id !== undefined) existing.user_id = data.user_id;
        if (data.category !== undefined) existing.category = data.category;
        if (data.message_id !== undefined) existing.message_id = data.message_id;
        if (data.extension !== undefined) existing.extension = data.extension;
        if (data.presigned_url !== undefined) existing.presigned_url = data.presigned_url;
        if (data.media_url !== undefined) existing.media_url = data.media_url;

        this.medias = { ...current, [key]: existing };
        this.setMediasToLocalStorage();
      }
    };

    // Tambah/perbarui banyak media sekaligus (diff per message_id)
    SetMany = (items: Partial<MioModels.MediaData>[]): void => {
      const current = this.medias;
      const next: Record<string, MioModels.Media> = current ? { ...current } : {};
      let hasChanges = current === null;

      for (const item of items) {
        const key = item.message_id;
        if (key === null || key === undefined || key === '') {
          continue;
        }

        const existing =
          current && Object.prototype.hasOwnProperty.call(current, key) ? current[key] : undefined;

        if (existing === undefined) {
          next[key] = new MioModels.Media(item);
          hasChanges = true;
        } else if (!this.isSame(existing, item)) {
          existing.Assign(item);
          hasChanges = true;
        }
      }

      if (hasChanges) {
        this.medias = next;
        this.setMediasToLocalStorage();
      }
    };

    // Ambil 1 media dari state lokal berdasarkan message_id
    GetByMessageId = (messageId: string | null | undefined): MioModels.Media | null => {
      if (
        this.medias === null ||
        messageId === null ||
        messageId === undefined ||
        messageId === ''
      ) {
        return null;
      }

      return Object.prototype.hasOwnProperty.call(this.medias, messageId)
        ? this.medias[messageId]
        : null;
    };

    // Hapus 1 media dari state lokal berdasarkan message_id
    Delete = (messageId: string | null | undefined): void => {
      if (
        this.medias === null ||
        messageId === null ||
        messageId === undefined ||
        messageId === ''
      ) {
        return;
      }

      if (!Object.prototype.hasOwnProperty.call(this.medias, messageId)) {
        return;
      }

      const updated = { ...this.medias };
      delete updated[messageId];
      this.medias = updated;
      this.setMediasToLocalStorage();
    };

    private writeLocalStorage = (key: string, value: unknown): void => {
      if (typeof window === 'undefined' || typeof localStorage === 'undefined') {
        return;
      }

      if (value === null || value === undefined) {
        localStorage.removeItem(key);
        return;
      }

      localStorage.setItem(key, JSON.stringify($state.snapshot(value)));
    };

    private removeMediasFromLocalStorage = (): void => {
      this.writeLocalStorage(MediaDataState.STORAGE_KEY, null);
    };

    // Saat paired, hapus cache medias di localStorage
    private setMediasToLocalStorage = (): void => {
      if (bws.isPaired()) {
        this.removeMediasFromLocalStorage();
        return;
      }

      this.writeLocalStorage(MediaDataState.STORAGE_KEY, this.medias);
    };

    private getLocalStorage = (): void => {
      if (typeof window === 'undefined' || typeof localStorage === 'undefined') {
        return;
      }

      const raw = localStorage.getItem(MediaDataState.STORAGE_KEY);
      if (raw === null || raw === '') return;

      try {
        const parsed = JSON.parse(raw) as Record<string, Partial<MioModels.MediaData>>;
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
          return;
        }

        const map: Record<string, MioModels.Media> = {};
        for (const [key, item] of Object.entries(parsed)) {
          if (item && typeof item === 'object') {
            map[key] = new MioModels.Media(item);
          }
        }
        this.medias = map;
      } catch {
        return;
      }
    };
  }
}
