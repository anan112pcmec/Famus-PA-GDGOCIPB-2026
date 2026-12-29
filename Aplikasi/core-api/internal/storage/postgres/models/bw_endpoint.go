package pg_models

func (Users) BotWhatsappEndpointName() string {
	return "/users"
} // Passed

func (UserAICredential) BotWhatsappEndpointName() string {
	return "/user-ai-credentials"
} // Passed

func (UserConstraintPrompt) BotWhatsappEndpointName() string {
	return "/user-custom-ai-prompts"
} // Passed

func (UserSettings) BotWhatsappEndpointName() string {
	return "/user-settings"
} // Passed

func (PrivacyRelationExclusion) BotWhatsappEndpointName() string {
	return "/privacy-relation-exclusions"
} // Passed

func (ChatEntities) BotWhatsappEndpointName() string {
	return "/chat-entities"
} // Passed

func (ScheduledChat) BotWhatsappEndpointName() string {
	return "/scheduled-chats"
} // Passed

func (UserModelPreference) BotWhatsappEndpointName() string {
	return "/user-model-preference"
} // Passed

func (ModelRateLimit) BotWhatsappEndpointName() string {
	return "/model-rate-limit"
} // Passed
