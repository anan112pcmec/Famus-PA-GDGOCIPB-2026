// global.svelte.ts

import { GlobalBlueprint } from './blueprint.svelte';

export const BotWhatsappState = GlobalBlueprint.BotWhatsappState.Init();
export const UsersDataState = GlobalBlueprint.UserDataState.Init();
export const DevicesTypeState = GlobalBlueprint.DevicesTypeState.Init();
export const MessagesChat = GlobalBlueprint.MessageDataState.Init();
export const MediaChat = GlobalBlueprint.MediaDataState.Init();
