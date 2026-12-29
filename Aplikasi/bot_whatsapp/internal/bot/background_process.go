package bot

import "context"

func (b *Bot) BackgroundProcess(ctx context.Context) {
	go b.watchTOMMMessageQueue(ctx) //  Melakukan pengawasan pada data pesan hanya teks
	go b.watchTWMMessageQueue(ctx)  //  Melakukan pengawasan pada data pesan teks dan juga media
	go b.watchRespondChatQueue(ctx) // Melakukan pengawasan pada data pesan balasan
	go b.watchTOCContactQueue(ctx)  // Melakukan pengawasan pada data contact
	go b.ConsumePhoneNumberChanged(ctx)
	go b.ConsumeScheduledChats(ctx)
	go b.ConsumeSendMessage(ctx)
	go b.ExecuteAllScheduledChat(ctx)
}
