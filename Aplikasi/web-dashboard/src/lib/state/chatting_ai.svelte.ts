import type { ModelsEnums } from '#lib/models/enums.ts';

export type AiChatRole = 'user' | 'model';
export type AiChatStatus = 'pending' | 'done' | 'error';

export interface AiChatMessageData {
  role: AiChatRole;
  content: string;
  status: AiChatStatus;
  model: ModelsEnums.Model | null;
  created_at: string;
}

export class AiChatMessage {
  role = $state<AiChatRole>('user');
  content = $state<string>('');
  status = $state<AiChatStatus>('done');
  model = $state<ModelsEnums.Model | null>(null);
  created_at = $state<string>('');

  constructor(data: Partial<AiChatMessageData> = {}) {
    this.role = data.role === 'model' ? 'model' : 'user';
    this.content = data.content ?? '';
    this.status =
      data.status === 'pending' || data.status === 'error' || data.status === 'done'
        ? data.status
        : 'done';
    this.model = data.model ?? null;
    this.created_at = data.created_at ?? new Date().toISOString();
  }

  ToPlain(): AiChatMessageData {
    return {
      role: this.role,
      content: this.content,
      status: this.status,
      model: this.model ?? null,
      created_at: this.created_at,
    };
  }
}

class AiChatSessionState {
  private readonly storageKey = 'murot_ai_chat';

  messages = $state<AiChatMessage[]>([]);
  loaded = $state(false);

  constructor() {
    this.Init();
  }

  Init(): void {
    if (typeof sessionStorage === 'undefined') return;
    if (this.loaded) return;

    this.loaded = true;
    try {
      const raw = sessionStorage.getItem(this.storageKey);
      if (!raw) {
        this.messages = [];
        return;
      }

      const parsed: unknown = JSON.parse(raw);
      if (!Array.isArray(parsed)) {
        this.messages = [];
        return;
      }

      this.messages = parsed
        .filter(
          (item): item is Partial<AiChatMessageData> => item !== null && typeof item === 'object',
        )
        .map((item) => {
          const msg = new AiChatMessage(item);
          if (msg.status === 'pending') {
            msg.status = 'error';
            if (!msg.content) msg.content = 'Permintaan terputus saat halaman dimuat ulang.';
          }
          return msg;
        });
    } catch {
      this.messages = [];
    }
  }

  Snapshot(): AiChatMessageData[] {
    return this.messages.map((item) => item.ToPlain());
  }

  Save(): boolean {
    if (typeof sessionStorage === 'undefined') return false;

    try {
      sessionStorage.setItem(this.storageKey, JSON.stringify(this.Snapshot()));
      return true;
    } catch {
      return false;
    }
  }

  Add(
    role: AiChatRole,
    content: string,
    opts?: { model?: ModelsEnums.Model | null; status?: AiChatStatus },
  ): number {
    const msg = new AiChatMessage({
      role,
      content,
      model: opts?.model ?? null,
      status: opts?.status ?? 'done',
    });
    const index = this.messages.push(msg) - 1;
    this.Save();
    return index;
  }

  Update(
    index: number,
    patch: Partial<Pick<AiChatMessageData, 'content' | 'status' | 'model'>>,
  ): void {
    const target = this.messages[index];
    if (!target) return;

    if (patch.content !== undefined) target.content = patch.content;
    if (patch.status !== undefined) target.status = patch.status;
    if (patch.model !== undefined) target.model = patch.model ?? null;
    this.Save();
  }

  ToApiHistory(): { role: AiChatRole; content: string }[] {
    return this.messages
      .filter((item) => item.status === 'done' && item.content.trim().length > 0)
      .map((item) => ({
        role: item.role,
        content: item.content,
      }));
  }

  CleanUp(): void {
    this.messages = [];
    this.loaded = false;
    if (typeof sessionStorage !== 'undefined') {
      sessionStorage.removeItem(this.storageKey);
    }
  }
}

export const AiChatState = new AiChatSessionState();
