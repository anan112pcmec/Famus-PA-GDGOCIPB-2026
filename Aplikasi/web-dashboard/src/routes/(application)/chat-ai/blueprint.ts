export type ChatAIMode = 'chat' | 'edit';
export type ThreatSensitivity = 'Rendah' | 'Sedang' | 'Tinggi';
export type AssistantChatMode = 'Tanya jawab' | 'Proaktif';

export interface ChatAIFormState {
  mode: ChatAIMode;
  input: string;
  cleared: boolean;
  draftStatus: 'pending' | 'approved' | 'discarded';
  promptIdlePersona: string;
  promptIdlePersonaStyle: string;
  promptIdlePersonaBoundaries: string;
  replyWhenOnline: boolean;
  autoReplyEnabled: boolean;
  threatSensitivity: ThreatSensitivity;
  chatMode: AssistantChatMode;
}

export class ChatAIBlueprint {
  readonly sensitivityOptions: ThreatSensitivity[] = ['Rendah', 'Sedang', 'Tinggi'];
  readonly chatModeOptions: AssistantChatMode[] = ['Tanya jawab', 'Proaktif'];

  createDefaultForm(): ChatAIFormState {
    return {
      mode: 'chat',
      input: '',
      cleared: false,
      draftStatus: 'pending',
      promptIdlePersona: '',
      promptIdlePersonaStyle: '',
      promptIdlePersonaBoundaries: '',
      replyWhenOnline: false,
      autoReplyEnabled: false,
      threatSensitivity: 'Sedang',
      chatMode: 'Tanya jawab',
    };
  }
}
