import type { ModelsEnums } from '#lib/models/enums.ts';
import type { PgModels } from '#lib/models/models_pg.svelte.ts';

export interface ModelPreference {
  text_analyze: string;
  media_analyze: string;
  summarize_analyze: string;
  respond_chat: string;
  contact_analyze: string;
}

export interface AsistenViewState {
  questionInput: string;
  autoReplyIdle: boolean;
  replyWhenOnline: boolean;
  personaText: string;
  boundariesText: string;
  draftStatus: 'pending' | 'approved' | 'editing';
  userModelPreferences: ModelPreference;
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
        text_analyze: 'gemma-3-27b-it',
        media_analyze: 'gemini-3.5-flash-lite',
        summarize_analyze: 'gemini-3.8-flash',
        respond_chat: 'gemma-4-26b-a4b-it',
        contact_analyze: 'gemma-4-31b-it',
      },
    };
  }
}
