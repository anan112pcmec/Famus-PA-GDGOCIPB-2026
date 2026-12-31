import { PgModels } from '#lib/models/models_pg.ts';
import { BotWAWs } from '#lib/websocket_payload/payload.ts';

// Kalo Get Tuh dari database
// Kalo Update dari ui interaction jadi skema nya method update itu akan mengupdate field yang hanya tidak null
// Kalo Delete hapus dari database dulu, kalau berhasil baru hapus dari state lokal
// Kalo Create post ke database dulu, kalau 200 atau 201 baru masukkan ke state lokal
export namespace GlobalBlueprint {
  export class DevicesTypeState {
    private type!: 'MOBILE' | 'DEKSTOP';

    setMobile = (): void => {
      this.type = 'MOBILE';
    };

    setDekstop = (): void => {
      this.type = 'MOBILE';
    };

    isMobile = (): boolean => {
      return this.type === 'MOBILE';
    };

    isDekstop = (): boolean => {
      return this.type === 'DEKSTOP';
    };
  }

  export class BotWhatsappState {
    wsconnection!: WebSocket | null;
    private status!: 'PAIRING' | 'PAIRED' | 'UNPAIRING' | 'UNPAIRED' | null;
    pairing_code: string | null;
    private onMessage: ((e: MessageEvent) => void) | null = null;
    private onClose: (() => void) | null = null;
    private boundWs: WebSocket | null = null;

    // Langkah pertama adalah memasukan websocket yang terhubung
    static InitConnection = (ws: WebSocket): BotWhatsappState => {
      return new BotWhatsappState(null, ws);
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

      const { PairingInformation, PairingInformationEnums, SessionStatus, SessionStatusEnums } =
        BotWAWs.EventFromApplication.Enums;

      const onMessage = (e: MessageEvent): void => {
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
          }
          return;
        }

        // Event lain (LLM_CREDENTIAL, SEND_MESSAGE_STATUS, CREDENTIAL_NOT_VALID) belum dipakai di MVP
      };

      const onClose = (): void => {
        this.DetachListener();
        if (this.wsconnection === ws) {
          this.wsconnection = null;
        }
      };

      this.boundWs = ws;
      this.onMessage = onMessage;
      this.onClose = onClose;

      ws.addEventListener('message', onMessage);
      ws.addEventListener('close', onClose);
    };

    DetachListener = (): void => {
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
    CheckStatus = (cred: Partial<PgModels.Users>): number => {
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

    Pairing = (cred: Partial<PgModels.Users>): number => {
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

    Unpairing = (cred: Partial<PgModels.Users>): number => {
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

    constructor(
      d: 'PAIRING' | 'PAIRED' | 'UNPAIRING' | 'UNPAIRED' | null,
      wsconnection: WebSocket | null = null,
    ) {
      this.status = d;
      this.wsconnection = wsconnection;
      this.pairing_code = null;
    }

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
  }

  export class UserDataState {
    u!: PgModels.Users | null;
    as!: PgModels.AuthSession | null;
    uac!: PgModels.UserAICredential | null;
    bs!: PgModels.BotSession | null;
    cl!: PgModels.ConsentLog | null;
    ump!: PgModels.UserModelPreference | null;
    ucp!: PgModels.UserConstraintPrompt | null;
    us!: PgModels.UserSettings | null;
    upct!: Record<string, PgModels.UserPreferredChatType> | null; // key: chat_type
    uprt!: Record<string, PgModels.UserPreferredRelationType> | null; // key: relation_type
    pre!: Record<string, PgModels.PrivacyRelationExclusion> | null; // key: relation
    ce!: Record<string, PgModels.ChatEntities> | null;
    sc!: Record<string, PgModels.ScheduledChat> | null;
    t!: Record<string, PgModels.Transaction> | null;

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
    }

    // Users (Single)
    GetUsers = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.Users({
        email: this.u?.email,
        password_hash: this.u?.password_hash,
      });
      const res = await req.Get(1, fetchFn);
      if (res.status === 200) {
        const val: PgModels.Users | undefined = res.out?.[0];
        this.u = val === undefined ? null : val;
      }
      return res.status;
    };

    UpdateUsers = async (
      data: Partial<PgModels.Users>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.Users(data);
      if (d.id === null || d.id === '') {
        return 400;
      }

      const res = await d.Patch(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = new PgModels.Users(this.u);
      let hasUpdate = false;

      if (data.id !== null && data.id !== undefined) {
        next.id = data.id;
        hasUpdate = true;
      }
      if (data.email !== null && data.email !== undefined) {
        next.email = data.email;
        hasUpdate = true;
      }
      if (data.password_hash !== null && data.password_hash !== undefined) {
        next.password_hash = data.password_hash;
        hasUpdate = true;
      }
      if (data.display_name !== null && data.display_name !== undefined) {
        next.display_name = data.display_name;
        hasUpdate = true;
      }
      if (data.phone_number !== null && data.phone_number !== undefined) {
        next.phone_number = data.phone_number;
        hasUpdate = true;
      }
      if (data.created_at !== null && data.created_at !== undefined) {
        next.created_at = data.created_at;
        hasUpdate = true;
      }
      if (data.updated_at !== null && data.updated_at !== undefined) {
        next.updated_at = data.updated_at;
        hasUpdate = true;
      }

      if (hasUpdate) this.u = next;

      return res;
    };

    DeleteUsers = async (
      data: Partial<PgModels.Users>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.Users(data);
      if (d.id === null || d.id === '') {
        return 400;
      }

      const res = await d.Delete(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.u?.id === d.id) {
        this.u = null;
      }

      return res;
    };

    // AuthSession (Single)
    GetAuthSession = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.AuthSession({ user_id: userId });
      const res = await req.Get(1, fetchFn);
      if (res.status === 200) {
        const val: PgModels.AuthSession | undefined = res.out?.[0];
        this.as = val === undefined ? null : val;
      }
      return res.status;
    };

    UpdateAuthSession = async (
      data: Partial<PgModels.AuthSession>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.AuthSession(data);
      if (d.id === null || d.id === '') {
        return 400;
      }

      const res = await d.Patch(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = new PgModels.AuthSession(this.as);
      let hasUpdate = false;

      if (data.id !== null && data.id !== undefined) {
        next.id = data.id;
        hasUpdate = true;
      }
      if (data.user_id !== null && data.user_id !== undefined) {
        next.user_id = data.user_id;
        hasUpdate = true;
      }
      if (data.ip_address !== null && data.ip_address !== undefined) {
        next.ip_address = data.ip_address;
        hasUpdate = true;
      }
      if (data.revoked_at !== null && data.revoked_at !== undefined) {
        next.revoked_at = data.revoked_at;
        hasUpdate = true;
      }
      if (data.created_at !== null && data.created_at !== undefined) {
        next.created_at = data.created_at;
        hasUpdate = true;
      }

      if (hasUpdate) this.as = next;

      return res;
    };

    DeleteAuthSession = async (
      data: Partial<PgModels.AuthSession>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.AuthSession(data);
      if (d.id === null || d.id === '') {
        return 400;
      }

      const res = await d.Delete(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.as?.id === d.id) {
        this.as = null;
      }

      return res;
    };

    CreateAuthSession = async (
      data: Partial<PgModels.AuthSession>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.AuthSession(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(undefined, fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      this.as = d;

      return res;
    };

    // UserAICredential (Single)
    GetUserAICredential = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.UserAICredential({ user_id: userId });
      const res = await req.Get(1, fetchFn);
      if (res.status === 200) {
        const val: PgModels.UserAICredential | undefined = res.out?.[0];
        this.uac = val === undefined ? null : val;
      }
      return res.status;
    };

    UpdateUserAICredential = async (
      data: Partial<PgModels.UserAICredential>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserAICredential(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Patch(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = new PgModels.UserAICredential(this.uac);
      let hasUpdate = false;

      if (data.user_id !== null && data.user_id !== undefined) {
        next.user_id = data.user_id;
        hasUpdate = true;
      }
      if (data.gemini_api_key_enc !== null && data.gemini_api_key_enc !== undefined) {
        next.gemini_api_key_enc = data.gemini_api_key_enc;
        hasUpdate = true;
      }
      if (data.tier !== null && data.tier !== undefined) {
        next.tier = data.tier;
        hasUpdate = true;
      }
      if (data.updated_at !== null && data.updated_at !== undefined) {
        next.updated_at = data.updated_at;
        hasUpdate = true;
      }

      if (hasUpdate) this.uac = next;

      return res;
    };

    DeleteUserAICredential = async (
      data: Partial<PgModels.UserAICredential>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserAICredential(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Delete(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.uac?.user_id === d.user_id) {
        this.uac = null;
      }

      return res;
    };

    CreateUserAICredential = async (
      data: Partial<PgModels.UserAICredential>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserAICredential(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(undefined, fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      this.uac = d;

      return res;
    };

    // BotSession (Single)
    GetBotSession = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.BotSession({ user_id: userId });
      const res = await req.Get(1, fetchFn);
      if (res.status === 200) {
        const val: PgModels.BotSession | undefined = res.out?.[0];
        this.bs = val === undefined ? null : val;
      }
      return res.status;
    };

    UpdateBotSession = async (
      data: Partial<PgModels.BotSession>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.BotSession(data);
      if (d.id === null || d.id === '') {
        return 400;
      }

      const res = await d.Patch(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = new PgModels.BotSession(this.bs);
      let hasUpdate = false;

      if (data.id !== null && data.id !== undefined) {
        next.id = data.id;
        hasUpdate = true;
      }
      if (data.user_id !== null && data.user_id !== undefined) {
        next.user_id = data.user_id;
        hasUpdate = true;
      }
      if (data.phone_number !== null && data.phone_number !== undefined) {
        next.phone_number = data.phone_number;
        hasUpdate = true;
      }
      if (data.status !== null && data.status !== undefined) {
        next.status = data.status;
        hasUpdate = true;
      }
      if (data.pairing_requested_at !== null && data.pairing_requested_at !== undefined) {
        next.pairing_requested_at = data.pairing_requested_at;
        hasUpdate = true;
      }
      if (data.paired_at !== null && data.paired_at !== undefined) {
        next.paired_at = data.paired_at;
        hasUpdate = true;
      }
      if (data.ended_at !== null && data.ended_at !== undefined) {
        next.ended_at = data.ended_at;
        hasUpdate = true;
      }
      if (data.created_at !== null && data.created_at !== undefined) {
        next.created_at = data.created_at;
        hasUpdate = true;
      }

      if (hasUpdate) this.bs = next;

      return res;
    };

    DeleteBotSession = async (
      data: Partial<PgModels.BotSession>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.BotSession(data);
      if (d.id === null || d.id === '') {
        return 400;
      }

      const res = await d.Delete(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.bs?.id === d.id) {
        this.bs = null;
      }

      return res;
    };

    CreateBotSession = async (
      data: Partial<PgModels.BotSession>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.BotSession(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(undefined, fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      this.bs = d;

      return res;
    };

    // ConsentLog (Single)
    GetConsentLog = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.ConsentLog({ user_id: userId });
      const res = await req.Get(1, fetchFn);
      if (res.status === 200) {
        const val: PgModels.ConsentLog | undefined = res.out?.[0];
        this.cl = val === undefined ? null : val;
      }
      return res.status;
    };

    UpdateConsentLog = async (
      data: Partial<PgModels.ConsentLog>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ConsentLog(data);
      if (d.id === null) {
        return 400;
      }

      const res = await d.Patch(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = new PgModels.ConsentLog(this.cl);
      let hasUpdate = false;

      if (data.id !== null && data.id !== undefined) {
        next.id = data.id;
        hasUpdate = true;
      }
      if (data.user_id !== null && data.user_id !== undefined) {
        next.user_id = data.user_id;
        hasUpdate = true;
      }
      if (data.granted !== null && data.granted !== undefined) {
        next.granted = data.granted;
        hasUpdate = true;
      }
      if (data.changed_at !== null && data.changed_at !== undefined) {
        next.changed_at = data.changed_at;
        hasUpdate = true;
      }
      if (data.ip_address !== null && data.ip_address !== undefined) {
        next.ip_address = data.ip_address;
        hasUpdate = true;
      }

      if (hasUpdate) this.cl = next;

      return res;
    };

    DeleteConsentLog = async (
      data: Partial<PgModels.ConsentLog>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ConsentLog(data);
      if (d.id === null) {
        return 400;
      }

      const res = await d.Delete(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.cl?.id === d.id) {
        this.cl = null;
      }

      return res;
    };

    CreateConsentLog = async (
      data: Partial<PgModels.ConsentLog>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ConsentLog(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(undefined, fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      this.cl = d;

      return res;
    };

    // UserModelPreference (Single)
    GetUserModelPreference = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.UserModelPreference({ user_id: userId });
      const res = await req.Get(1, fetchFn);
      if (res.status === 200) {
        const val: PgModels.UserModelPreference | undefined = res.out?.[0];
        this.ump = val === undefined ? null : val;
      }
      return res.status;
    };

    UpdateUserModelPreference = async (
      data: Partial<PgModels.UserModelPreference>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserModelPreference(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Patch(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = new PgModels.UserModelPreference(this.ump);
      let hasUpdate = false;

      if (data.user_id !== null && data.user_id !== undefined) {
        next.user_id = data.user_id;
        hasUpdate = true;
      }
      if (data.text_analyze !== null && data.text_analyze !== undefined) {
        next.text_analyze = data.text_analyze;
        hasUpdate = true;
      }
      if (data.media_analyze !== null && data.media_analyze !== undefined) {
        next.media_analyze = data.media_analyze;
        hasUpdate = true;
      }
      if (data.summarize_analyze !== null && data.summarize_analyze !== undefined) {
        next.summarize_analyze = data.summarize_analyze;
        hasUpdate = true;
      }
      if (data.respond_chat !== null && data.respond_chat !== undefined) {
        next.respond_chat = data.respond_chat;
        hasUpdate = true;
      }
      if (data.contact_analyze !== null && data.contact_analyze !== undefined) {
        next.contact_analyze = data.contact_analyze;
        hasUpdate = true;
      }
      if (data.updated_at !== null && data.updated_at !== undefined) {
        next.updated_at = data.updated_at;
        hasUpdate = true;
      }

      if (hasUpdate) this.ump = next;

      return res;
    };

    DeleteUserModelPreference = async (
      data: Partial<PgModels.UserModelPreference>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserModelPreference(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Delete(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.ump?.user_id === d.user_id) {
        this.ump = null;
      }

      return res;
    };

    CreateUserModelPreference = async (
      data: Partial<PgModels.UserModelPreference>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserModelPreference(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(undefined, fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      this.ump = d;

      return res;
    };

    // UserConstraintPrompt (Single)
    GetUserConstraintPrompt = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.UserConstraintPrompt({ user_id: userId });
      const res = await req.Get(1, fetchFn);
      if (res.status === 200) {
        const val: PgModels.UserConstraintPrompt | undefined = res.out?.[0];
        this.ucp = val === undefined ? null : val;
      }
      return res.status;
    };

    UpdateUserConstraintPrompt = async (
      data: Partial<PgModels.UserConstraintPrompt>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserConstraintPrompt(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Patch(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = new PgModels.UserConstraintPrompt(this.ucp);
      let hasUpdate = false;

      if (data.user_id !== null && data.user_id !== undefined) {
        next.user_id = data.user_id;
        hasUpdate = true;
      }
      if (data.threat_level_prompt !== null && data.threat_level_prompt !== undefined) {
        next.threat_level_prompt = data.threat_level_prompt;
        hasUpdate = true;
      }
      if (data.chat_type_prompt !== null && data.chat_type_prompt !== undefined) {
        next.chat_type_prompt = data.chat_type_prompt;
        hasUpdate = true;
      }
      if (data.transaction_prompt !== null && data.transaction_prompt !== undefined) {
        next.transaction_prompt = data.transaction_prompt;
        hasUpdate = true;
      }
      if (data.updated_at !== null && data.updated_at !== undefined) {
        next.updated_at = data.updated_at;
        hasUpdate = true;
      }

      if (hasUpdate) this.ucp = next;

      return res;
    };

    DeleteUserConstraintPrompt = async (
      data: Partial<PgModels.UserConstraintPrompt>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserConstraintPrompt(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Delete(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.ucp?.user_id === d.user_id) {
        this.ucp = null;
      }

      return res;
    };

    CreateUserConstraintPrompt = async (
      data: Partial<PgModels.UserConstraintPrompt>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserConstraintPrompt(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(undefined, fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      this.ucp = d;

      return res;
    };

    // UserSettings (Single)
    GetUserSettings = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.UserSettings({ user_id: userId });
      const res = await req.Get(1, fetchFn);
      if (res.status === 200) {
        const val: PgModels.UserSettings | undefined = res.out?.[0];
        this.us = val === undefined ? null : val;
      }
      return res.status;
    };

    UpdateUserSettings = async (
      data: Partial<PgModels.UserSettings>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserSettings(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Patch(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      const next = new PgModels.UserSettings(this.us);
      let hasUpdate = false;

      if (data.user_id !== null && data.user_id !== undefined) {
        next.user_id = data.user_id;
        hasUpdate = true;
      }
      if (data.capture_images !== null && data.capture_images !== undefined) {
        next.capture_images = data.capture_images;
        hasUpdate = true;
      }
      if (data.capture_documents !== null && data.capture_documents !== undefined) {
        next.capture_documents = data.capture_documents;
        hasUpdate = true;
      }
      if (data.capture_audio !== null && data.capture_audio !== undefined) {
        next.capture_audio = data.capture_audio;
        hasUpdate = true;
      }
      if (data.capture_video !== null && data.capture_video !== undefined) {
        next.capture_video = data.capture_video;
        hasUpdate = true;
      }
      if (data.track_transactions !== null && data.track_transactions !== undefined) {
        next.track_transactions = data.track_transactions;
        hasUpdate = true;
      }
      if (data.monitoring_type !== null && data.monitoring_type !== undefined) {
        next.monitoring_type = data.monitoring_type;
        hasUpdate = true;
      }
      if (data.reply_when_online !== null && data.reply_when_online !== undefined) {
        next.reply_when_online = data.reply_when_online;
        hasUpdate = true;
      }
      if (data.auto_reply_enabled !== null && data.auto_reply_enabled !== undefined) {
        next.auto_reply_enabled = data.auto_reply_enabled;
        hasUpdate = true;
      }
      if (data.idle_persona_description !== null && data.idle_persona_description !== undefined) {
        next.idle_persona_description = data.idle_persona_description;
        hasUpdate = true;
      }
      if (data.idle_persona_style !== null && data.idle_persona_style !== undefined) {
        next.idle_persona_style = data.idle_persona_style;
        hasUpdate = true;
      }
      if (data.idle_persona_boundaries !== null && data.idle_persona_boundaries !== undefined) {
        next.idle_persona_boundaries = data.idle_persona_boundaries;
        hasUpdate = true;
      }
      if (data.threat_sensitivity !== null && data.threat_sensitivity !== undefined) {
        next.threat_sensitivity = data.threat_sensitivity;
        hasUpdate = true;
      }
      if (data.dashboard_preferences !== null && data.dashboard_preferences !== undefined) {
        next.dashboard_preferences = data.dashboard_preferences;
        hasUpdate = true;
      }
      if (data.created_at !== null && data.created_at !== undefined) {
        next.created_at = data.created_at;
        hasUpdate = true;
      }
      if (data.updated_at !== null && data.updated_at !== undefined) {
        next.updated_at = data.updated_at;
        hasUpdate = true;
      }

      if (hasUpdate) this.us = next;

      return res;
    };

    DeleteUserSettings = async (
      data: Partial<PgModels.UserSettings>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserSettings(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Delete(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.us?.user_id === d.user_id) {
        this.us = null;
      }

      return res;
    };

    CreateUserSettings = async (
      data: Partial<PgModels.UserSettings>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.UserSettings(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(undefined, fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      this.us = d;

      return res;
    };

    // UserPreferredChatType (Record, key: chat_type)
    GetUserPreferredChatType = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.UserPreferredChatType({ user_id: userId });
      const res = await req.Get(0, fetchFn);
      if (res.status === 200) {
        const val: PgModels.UserPreferredChatType[] | undefined = res.out;
        if (val === undefined) {
          this.upct = null;
        } else {
          const map: Record<string, PgModels.UserPreferredChatType> = {};
          for (const item of val) {
            if (item.chat_type !== null && item.chat_type !== undefined && item.chat_type !== '') {
              map[item.chat_type] = item;
            }
          }
          this.upct = map;
        }
      }
      return res.status;
    };

    UpdateUserPreferredChatType = async (
      data: Partial<PgModels.UserPreferredChatType>,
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

      const res = await d.Patch(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      const current = this.upct ?? {};
      const existing = Object.prototype.hasOwnProperty.call(current, key)
        ? current[key]
        : undefined;
      const next = new PgModels.UserPreferredChatType(existing);
      let hasUpdate = false;

      if (existing === undefined) {
        next.chat_type = key;
        hasUpdate = true;
      }
      if (data.id !== null && data.id !== undefined) {
        next.id = data.id;
        hasUpdate = true;
      }
      if (data.user_id !== null && data.user_id !== undefined) {
        next.user_id = data.user_id;
        hasUpdate = true;
      }
      if (data.weight !== null && data.weight !== undefined) {
        next.weight = data.weight;
        hasUpdate = true;
      }
      if (data.updated_at !== null && data.updated_at !== undefined) {
        next.updated_at = data.updated_at;
        hasUpdate = true;
      }

      if (hasUpdate) {
        this.upct = { ...current, [key]: next };
      }

      return res;
    };

    DeleteUserPreferredChatType = async (
      data: Partial<PgModels.UserPreferredChatType>,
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

      const res = await d.Delete(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.upct !== null && Object.prototype.hasOwnProperty.call(this.upct, key)) {
        const updated = { ...this.upct };
        delete updated[key];
        this.upct = updated;
      }

      return res;
    };

    CreateUserPreferredChatType = async (
      data: Partial<PgModels.UserPreferredChatType>,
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

      const res = await d.Post(undefined, fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      const current = this.upct ?? {};
      this.upct = { ...current, [key]: d };

      return res;
    };

    // UserPreferredRelationType (Record, key: relation_type)
    GetUserPreferredRelationType = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.UserPreferredRelationType({ user_id: userId });
      const res = await req.Get(0, fetchFn);
      if (res.status === 200) {
        const val: PgModels.UserPreferredRelationType[] | undefined = res.out;
        if (val === undefined) {
          this.uprt = null;
        } else {
          const map: Record<string, PgModels.UserPreferredRelationType> = {};
          for (const item of val) {
            if (
              item.relation_type !== null &&
              item.relation_type !== undefined &&
              item.relation_type !== ''
            ) {
              map[item.relation_type] = item;
            }
          }
          this.uprt = map;
        }
      }
      return res.status;
    };

    UpdateUserPreferredRelationType = async (
      data: Partial<PgModels.UserPreferredRelationType>,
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

      const res = await d.Patch(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      const current = this.uprt ?? {};
      const existing = Object.prototype.hasOwnProperty.call(current, key)
        ? current[key]
        : undefined;
      const next = new PgModels.UserPreferredRelationType(existing);
      let hasUpdate = false;

      if (existing === undefined) {
        next.relation_type = key;
        hasUpdate = true;
      }
      if (data.id !== null && data.id !== undefined) {
        next.id = data.id;
        hasUpdate = true;
      }
      if (data.user_id !== null && data.user_id !== undefined) {
        next.user_id = data.user_id;
        hasUpdate = true;
      }
      if (data.weight !== null && data.weight !== undefined) {
        next.weight = data.weight;
        hasUpdate = true;
      }
      if (data.updated_at !== null && data.updated_at !== undefined) {
        next.updated_at = data.updated_at;
        hasUpdate = true;
      }

      if (hasUpdate) {
        this.uprt = { ...current, [key]: next };
      }

      return res;
    };

    DeleteUserPreferredRelationType = async (
      data: Partial<PgModels.UserPreferredRelationType>,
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

      const res = await d.Delete(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.uprt !== null && Object.prototype.hasOwnProperty.call(this.uprt, key)) {
        const updated = { ...this.uprt };
        delete updated[key];
        this.uprt = updated;
      }

      return res;
    };

    CreateUserPreferredRelationType = async (
      data: Partial<PgModels.UserPreferredRelationType>,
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

      const res = await d.Post(undefined, fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      const current = this.uprt ?? {};
      this.uprt = { ...current, [key]: d };

      return res;
    };

    // PrivacyRelationExclusion (Record, key: relation)
    GetPrivacyRelationExclusion = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.PrivacyRelationExclusion({ user_id: userId });
      const res = await req.Get(0, fetchFn);
      if (res.status === 200) {
        const val: PgModels.PrivacyRelationExclusion[] | undefined = res.out;
        if (val === undefined) {
          this.pre = null;
        } else {
          const map: Record<string, PgModels.PrivacyRelationExclusion> = {};
          for (const item of val) {
            if (item.relation !== null && item.relation !== undefined && item.relation !== '') {
              map[item.relation] = item;
            }
          }
          this.pre = map;
        }
      }
      return res.status;
    };

    UpdatePrivacyRelationExclusion = async (
      data: Partial<PgModels.PrivacyRelationExclusion>,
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

      const res = await d.Patch(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      const current = this.pre ?? {};
      const existing = Object.prototype.hasOwnProperty.call(current, key)
        ? current[key]
        : undefined;
      const next = new PgModels.PrivacyRelationExclusion(existing);
      let hasUpdate = false;

      if (existing === undefined) {
        next.relation = key;
        hasUpdate = true;
      }
      if (data.id !== null && data.id !== undefined) {
        next.id = data.id;
        hasUpdate = true;
      }
      if (data.user_id !== null && data.user_id !== undefined) {
        next.user_id = data.user_id;
        hasUpdate = true;
      }
      if (data.created_at !== null && data.created_at !== undefined) {
        next.created_at = data.created_at;
        hasUpdate = true;
      }

      if (hasUpdate) {
        this.pre = { ...current, [key]: next };
      }

      return res;
    };

    DeletePrivacyRelationExclusion = async (
      data: Partial<PgModels.PrivacyRelationExclusion>,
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

      const res = await d.Delete(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.pre !== null && Object.prototype.hasOwnProperty.call(this.pre, key)) {
        const updated = { ...this.pre };
        delete updated[key];
        this.pre = updated;
      }

      return res;
    };

    CreatePrivacyRelationExclusion = async (
      data: Partial<PgModels.PrivacyRelationExclusion>,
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

      const res = await d.Post(undefined, fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      const current = this.pre ?? {};
      this.pre = { ...current, [key]: d };

      return res;
    };

    // ChatEntities (Record, key: id)
    GetChatEntities = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.ChatEntities({ user_id: userId });
      const res = await req.Get(0, fetchFn);
      if (res.status === 200) {
        const val: PgModels.ChatEntities[] | undefined = res.out;
        if (val === undefined) {
          this.ce = null;
        } else {
          const map: Record<string, PgModels.ChatEntities> = {};
          for (const item of val) {
            if (item.id !== null && item.id !== undefined && item.id !== '') {
              map[item.id] = item;
            }
          }
          this.ce = map;
        }
      }
      return res.status;
    };

    UpdateChatEntities = async (
      data: Partial<PgModels.ChatEntities>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ChatEntities(data);
      const key = d.id;
      if (key === null || key === '') {
        return 400;
      }

      const res = await d.Patch(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      const current = this.ce ?? {};
      const existing = Object.prototype.hasOwnProperty.call(current, key)
        ? current[key]
        : undefined;
      const next = new PgModels.ChatEntities(existing);
      let hasUpdate = false;

      if (existing === undefined) {
        next.id = key;
        hasUpdate = true;
      }
      if (data.user_id !== null && data.user_id !== undefined) {
        next.user_id = data.user_id;
        hasUpdate = true;
      }
      if (data.wa_jid !== null && data.wa_jid !== undefined) {
        next.wa_jid = data.wa_jid;
        hasUpdate = true;
      }
      if (data.kind !== null && data.kind !== undefined) {
        next.kind = data.kind;
        hasUpdate = true;
      }
      if (data.display_name !== null && data.display_name !== undefined) {
        next.display_name = data.display_name;
        hasUpdate = true;
      }
      if (data.relation !== null && data.relation !== undefined) {
        next.relation = data.relation;
        hasUpdate = true;
      }
      if (data.classified_at !== null && data.classified_at !== undefined) {
        next.classified_at = data.classified_at;
        hasUpdate = true;
      }
      if (data.classified_by !== null && data.classified_by !== undefined) {
        next.classified_by = data.classified_by;
        hasUpdate = true;
      }
      if (data.nomor !== null && data.nomor !== undefined) {
        next.nomor = data.nomor;
        hasUpdate = true;
      }
      if (data.awasi !== null && data.awasi !== undefined) {
        next.awasi = data.awasi;
        hasUpdate = true;
      }
      if (data.created_at !== null && data.created_at !== undefined) {
        next.created_at = data.created_at;
        hasUpdate = true;
      }
      if (data.updated_at !== null && data.updated_at !== undefined) {
        next.updated_at = data.updated_at;
        hasUpdate = true;
      }

      if (hasUpdate) {
        this.ce = { ...current, [key]: next };
      }

      return res;
    };

    DeleteChatEntities = async (
      data: Partial<PgModels.ChatEntities>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ChatEntities(data);
      const key = d.id;
      if (key === null || key === '') {
        return 400;
      }

      const res = await d.Delete(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.ce !== null && Object.prototype.hasOwnProperty.call(this.ce, key)) {
        const updated = { ...this.ce };
        delete updated[key];
        this.ce = updated;
      }

      return res;
    };

    CreateChatEntities = async (
      data: Partial<PgModels.ChatEntities>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ChatEntities(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(undefined, fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      const key = d.id;
      if (key !== null && key !== '') {
        const current = this.ce ?? {};
        this.ce = { ...current, [key]: d };
      }

      return res;
    };

    // ScheduledChat (Record, key: id)
    GetScheduledChat = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.ScheduledChat({ user_id: userId });
      const res = await req.Get(0, fetchFn);
      if (res.status === 200) {
        const val: PgModels.ScheduledChat[] | undefined = res.out;
        if (val === undefined) {
          this.sc = null;
        } else {
          const map: Record<string, PgModels.ScheduledChat> = {};
          for (const item of val) {
            if (item.id !== null && item.id !== undefined && item.id !== '') {
              map[item.id] = item;
            }
          }
          this.sc = map;
        }
      }
      return res.status;
    };

    UpdateScheduledChat = async (
      data: Partial<PgModels.ScheduledChat>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ScheduledChat(data);
      const key = d.id;
      if (key === null || key === '') {
        return 400;
      }

      const res = await d.Patch(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      const current = this.sc ?? {};
      const existing = Object.prototype.hasOwnProperty.call(current, key)
        ? current[key]
        : undefined;
      const next = new PgModels.ScheduledChat(existing);
      let hasUpdate = false;

      if (existing === undefined) {
        next.id = key;
        hasUpdate = true;
      }
      if (data.user_id !== null && data.user_id !== undefined) {
        next.user_id = data.user_id;
        hasUpdate = true;
      }
      if (data.target_jid !== null && data.target_jid !== undefined) {
        next.target_jid = data.target_jid;
        hasUpdate = true;
      }
      if (data.target_kind !== null && data.target_kind !== undefined) {
        next.target_kind = data.target_kind;
        hasUpdate = true;
      }
      if (data.message_text !== null && data.message_text !== undefined) {
        next.message_text = data.message_text;
        hasUpdate = true;
      }
      if (data.scheduled_at !== null && data.scheduled_at !== undefined) {
        next.scheduled_at = data.scheduled_at;
        hasUpdate = true;
      }
      if (data.hari !== null && data.hari !== undefined) {
        next.hari = data.hari;
        hasUpdate = true;
      }
      if (data.last_taked_at !== null && data.last_taked_at !== undefined) {
        next.last_taked_at = data.last_taked_at;
        hasUpdate = true;
      }
      if (data.nomor !== null && data.nomor !== undefined) {
        next.nomor = data.nomor;
        hasUpdate = true;
      }
      if (data.display_name !== null && data.display_name !== undefined) {
        next.display_name = data.display_name;
        hasUpdate = true;
      }
      if (data.relation !== null && data.relation !== undefined) {
        next.relation = data.relation;
        hasUpdate = true;
      }
      if (data.created_at !== null && data.created_at !== undefined) {
        next.created_at = data.created_at;
        hasUpdate = true;
      }
      if (data.updated_at !== null && data.updated_at !== undefined) {
        next.updated_at = data.updated_at;
        hasUpdate = true;
      }

      if (hasUpdate) {
        this.sc = { ...current, [key]: next };
      }

      return res;
    };

    DeleteScheduledChat = async (
      data: Partial<PgModels.ScheduledChat>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ScheduledChat(data);
      const key = d.id;
      if (key === null || key === '') {
        return 400;
      }

      const res = await d.Delete(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.sc !== null && Object.prototype.hasOwnProperty.call(this.sc, key)) {
        const updated = { ...this.sc };
        delete updated[key];
        this.sc = updated;
      }

      return res;
    };

    CreateScheduledChat = async (
      data: Partial<PgModels.ScheduledChat>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.ScheduledChat(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(undefined, fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      const key = d.id;
      if (key !== null && key !== '') {
        const current = this.sc ?? {};
        this.sc = { ...current, [key]: d };
      }

      return res;
    };

    // Transaction (Record, key: id)
    GetTransaction = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const userId: string = this.u?.id ?? '';
      const req = new PgModels.Transaction({ user_id: userId });
      const res = await req.Get(0, fetchFn);
      if (res.status === 200) {
        const val: PgModels.Transaction[] | undefined = res.out;
        if (val === undefined) {
          this.t = null;
        } else {
          const map: Record<string, PgModels.Transaction> = {};
          for (const item of val) {
            if (item.id !== null && item.id !== undefined && item.id !== '') {
              map[item.id] = item;
            }
          }
          this.t = map;
        }
      }
      return res.status;
    };

    UpdateTransaction = async (
      data: Partial<PgModels.Transaction>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.Transaction(data);
      const key = d.id;
      if (key === null || key === '') {
        return 400;
      }

      const res = await d.Patch(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      const current = this.t ?? {};
      const existing = Object.prototype.hasOwnProperty.call(current, key)
        ? current[key]
        : undefined;
      const next = new PgModels.Transaction(existing);
      let hasUpdate = false;

      if (existing === undefined) {
        next.id = key;
        hasUpdate = true;
      }
      if (data.user_id !== null && data.user_id !== undefined) {
        next.user_id = data.user_id;
        hasUpdate = true;
      }
      if (data.type !== null && data.type !== undefined) {
        next.type = data.type;
        hasUpdate = true;
      }
      if (data.amount !== null && data.amount !== undefined) {
        next.amount = data.amount;
        hasUpdate = true;
      }
      if (data.currency !== null && data.currency !== undefined) {
        next.currency = data.currency;
        hasUpdate = true;
      }
      if (data.transaction_date !== null && data.transaction_date !== undefined) {
        next.transaction_date = data.transaction_date;
        hasUpdate = true;
      }
      if (data.counterparty !== null && data.counterparty !== undefined) {
        next.counterparty = data.counterparty;
        hasUpdate = true;
      }
      if (data.description !== null && data.description !== undefined) {
        next.description = data.description;
        hasUpdate = true;
      }
      if (data.source_message_id !== null && data.source_message_id !== undefined) {
        next.source_message_id = data.source_message_id;
        hasUpdate = true;
      }
      if (data.source_media_id !== null && data.source_media_id !== undefined) {
        next.source_media_id = data.source_media_id;
        hasUpdate = true;
      }
      if (data.created_at !== null && data.created_at !== undefined) {
        next.created_at = data.created_at;
        hasUpdate = true;
      }
      if (data.updated_at !== null && data.updated_at !== undefined) {
        next.updated_at = data.updated_at;
        hasUpdate = true;
      }

      if (hasUpdate) {
        this.t = { ...current, [key]: next };
      }

      return res;
    };

    DeleteTransaction = async (
      data: Partial<PgModels.Transaction>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.Transaction(data);
      const key = d.id;
      if (key === null || key === '') {
        return 400;
      }

      const res = await d.Delete(0, fetchFn);
      if (res !== 200) {
        return res;
      }

      if (this.t !== null && Object.prototype.hasOwnProperty.call(this.t, key)) {
        const updated = { ...this.t };
        delete updated[key];
        this.t = updated;
      }

      return res;
    };

    CreateTransaction = async (
      data: Partial<PgModels.Transaction>,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const d = new PgModels.Transaction(data);
      if (d.user_id === null || d.user_id === '') {
        return 400;
      }

      const res = await d.Post(undefined, fetchFn);
      if (res !== 200 && res !== 201) {
        return res;
      }

      const key = d.id;
      if (key !== null && key !== '') {
        const current = this.t ?? {};
        this.t = { ...current, [key]: d };
      }

      return res;
    };

    // GetAll -> Ambil semua attribute lalu assign ke instance ini sendiri
    GetAll = async (fetchFn: typeof fetch = fetch): Promise<void> => {
      await Promise.all([
        this.GetUsers(fetchFn),
        this.GetAuthSession(fetchFn),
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
      ]);
    };

    // Event (static)
    static AuthLogin = async (
      email: string,
      pass: string,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ status: number; out: PgModels.Users | null }> => {
      const req = new PgModels.Users({
        email,
        password_hash: pass,
      });

      const res = await req.Get(1, fetchFn);
      const first: PgModels.Users | undefined = res.out?.[0];
      const user: PgModels.Users | null = res.status === 200 && first !== undefined ? first : null;

      return {
        status: res.status,
        out: user,
      };
    };

    static AuthRegis = async (
      email: string,
      pass: string,
      displayName?: string,
      phoneNumber?: string,
      fetchFn: typeof fetch = fetch,
    ): Promise<number> => {
      const req = new PgModels.Users({
        email,
        password_hash: pass,
        display_name: displayName ?? null,
        phone_number: phoneNumber ?? null,
      });

      return await req.Post(undefined, fetchFn);
    };
  }
}
