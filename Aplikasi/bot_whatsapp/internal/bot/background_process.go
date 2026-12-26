package bot

import "context"

func (b *Bot) BackgroundProcess(ctx context.Context) {
	go b.watchTOMMMessageQueue(ctx)     //  Melakukan pengawasan pada data pesan hanya teks yang membutuhkan klasifikasi
	go b.watchTWMMessageQueue(ctx)      // Melakukan pengawasann pada data pesan teks disertai media yang membutuhkan klasifikasi
	go b.watchRespondChatQueue(ctx)     // Melakukan pengawasan pada data pesan teks yang menuntut pembalasan yang membutuhkan klasifikasi
	go b.watchTOCContactQueue(ctx)      // Melakukan pengawasan pada data kontak yang emmbutuhkan klasifikasi
	go b.ConsumeScheduledChats(ctx)     // Melakukan pemantauan pada channel perubahan data scheduled chats
	go b.ConsumeSendMessage(ctx)        // Melakukan pemantauan pada channel pengiriman pesan
	go b.ConsumePhoneNumberChanged(ctx) // Melakukan pemantauan pada penggantian nomor telfon
}
