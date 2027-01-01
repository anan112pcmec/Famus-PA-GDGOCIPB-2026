import type { MsModels } from '#lib/models/models_ms.svelte.ts';
import type { PgModels } from '#lib/models/models_pg.svelte.ts';
import { Request } from '#lib/request/standard.ts';

export namespace BotWAWs {
  export namespace ActionFromUser {
    export namespace Enums {
      export const ActionPairing = 'PAIRING' as const;
      export const ActionCheckStatus = 'CHECK_STATUS' as const;
      export const ActionUnpairing = 'UNPAIRING' as const;
      export const ActionSendMessage = 'SEND_MESSAGE' as const;

      export type Action =
        | typeof ActionPairing
        | typeof ActionCheckStatus
        | typeof ActionUnpairing
        | typeof ActionSendMessage;
    }

    export class Payload<T = unknown> {
      constructor(
        public action: BotWAWs.ActionFromUser.Enums.Action,
        public credential: PgModels.UsersData,
        public payload: T,
      ) {}

      Send = (ws: WebSocket): number => {
        if (
          typeof this.action !== 'string' ||
          this.action.trim() === '' ||
          this.credential === null ||
          this.credential === undefined
        ) {
          return 400;
        }

        if (ws === null || ws.readyState !== WebSocket.OPEN) {
          return 503;
        }

        try {
          ws.send(
            JSON.stringify({
              action: this.action,
              credential: this.credential,
              payload: this.payload ?? null,
            }),
          );
          return 200; // sekadar menandakan frame JSON berhasil dilempar ke socket
        } catch {
          return 500;
        }
      };
    }
  }

  export namespace EventFromApplication {
    export namespace Enums {
      export const PairingInformation = 'PAIRING_INFORMATION' as const;
      export namespace PairingInformationEnums {
        export const FailedPairing = 'FAILED_PAIRING' as const;
        export const Pairing = 'PAIRING' as const;
        export const Code = 'CODE' as const;
        export const Paired = 'PAIRED' as const;
        export const Unpairing = 'UNPAIRING' as const;
        export const Unpaired = 'UNPAIRED' as const;

        export type Status =
          | typeof FailedPairing
          | typeof Pairing
          | typeof Code
          | typeof Paired
          | typeof Unpairing
          | typeof Unpaired;
      }

      export const SessionStatus = 'SESSION_STATUS' as const;
      export namespace SessionStatusEnums {
        export const Connected = 'CONNECTED' as const;
        export const NotConnected = 'NOT_CONNECTED' as const;

        export type Status = typeof Connected | typeof NotConnected;
      }

      export const NotificationRealtime = 'NOTIFICATION_REALTIME' as const;
      export namespace NotificationRealtimeEnums {
        export const NewMessages = 'NEW_MESSAGES' as const;
        export const EditMessages = 'EDIT_MESSAGES' as const;
        export const NewChatEntities = 'NEW_CHAT_ENTITIES' as const;
        export const NewTransaction = 'NEW_TRANSACTION' as const;
        export const NewBotSessions = 'NEW_BOT_SESSIONS' as const;
        export const EditBotSessions = 'EDIT_BOT_SESSIONS' as const;

        export type Status =
          | typeof NewMessages
          | typeof EditMessages
          | typeof NewChatEntities
          | typeof NewTransaction
          | typeof NewBotSessions
          | typeof EditBotSessions;
      }

      export const LlmCredential = 'LLM_CREDENTIAL' as const;
      export const SendMessageStatus = 'SEND_MESSAGE_STATUS' as const;
      export const CredentialNotValid = 'CREDENTIAL_NOT_VALID' as const;

      export type Event =
        | typeof PairingInformation
        | typeof SessionStatus
        | typeof LlmCredential
        | typeof SendMessageStatus
        | typeof NotificationRealtime
        | typeof CredentialNotValid;
    }

    export namespace Payload {
      export class PairingInformationPayload {
        constructor(
          public status: BotWAWs.EventFromApplication.Enums.PairingInformationEnums.Status,
          public code: string | null,
        ) {}
      }

      export type SessionStatusPayload =
        BotWAWs.EventFromApplication.Enums.SessionStatusEnums.Status;

      export class RealtimeNotificationPayload<
        T =
          | PgModels.TransactionData
          | MsModels.MessageData
          | PgModels.ChatEntitiesData
          | PgModels.BotSessionData,
      > {
        constructor(
          public type: string,
          public payload: T,
        ) {}
      }
    }

    export class EventMessage<T = unknown> {
      private static readonly validEvents = new Set<string>([
        Enums.PairingInformation,
        Enums.SessionStatus,
        Enums.LlmCredential,
        Enums.NotificationRealtime,
        Enums.SendMessageStatus,
        Enums.CredentialNotValid,
      ]);

      constructor(
        public event: Enums.Event,
        public payload: T,
      ) {}

      static Catch = <T = unknown>(input: MessageEvent | string): EventMessage<T> | null => {
        const raw: unknown =
          typeof MessageEvent !== 'undefined' && input instanceof MessageEvent ? input.data : input;

        if (typeof raw !== 'string' || raw.trim() === '') {
          return null;
        }

        let parsed: unknown;
        try {
          parsed = JSON.parse(raw);
        } catch {
          return null;
        }

        if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
          return null;
        }

        const data = parsed as Record<string, unknown>;
        if (typeof data.event !== 'string' || !EventMessage.validEvents.has(data.event)) {
          return null;
        }

        return new EventMessage<T>(data.event as Enums.Event, (data.payload ?? null) as T);
      };
    }
  }
}
