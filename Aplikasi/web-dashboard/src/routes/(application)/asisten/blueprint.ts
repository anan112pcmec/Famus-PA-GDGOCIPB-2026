import type { PgModels } from '#lib/models/models_pg.svelte.ts';

export interface ModelPreference {
  text_analyze: string | null;
  media_analyze: string | null;
  summarize_analyze: string | null;
  respond_chat: string | null;
  contact_analyze: string | null;
}

export interface AsistenViewState {
  questionInput: string;
  autoReplyIdle: boolean;
  replyWhenOnline: boolean;
  personaText: string;
  boundariesText: string;
  draftStatus: 'pending' | 'approved' | 'editing';
  userModelPreferences: PgModels.UserModelPreference;
}

export class AsistenBlueprint {
  createDefaults(): AsistenViewState {
    return {
      questionInput: '',
      autoReplyIdle: false,
      replyWhenOnline: false,
      personaText: '',
      boundariesText: '',
      draftStatus: 'pending',
      userModelPreferences: {
        user_id: null,
      },
    };
  }
}
