package pg_models

type Models interface {
	Users | AuthSession | UserAICredential[[]byte] | BotSession | ConsentLog | UserConstraintPrompt | UserSettings | PrivacyRelationExclusion | ChatEntities | ScheduledChat | Transaction | UserModelPreference
}
