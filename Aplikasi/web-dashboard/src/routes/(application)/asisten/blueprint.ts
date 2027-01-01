export interface AsistenViewState {
	questionInput: string;
	autoReplyIdle: boolean;
	replyWhenOnline: boolean;
	personaText: string;
	boundariesText: string;
	draftStatus: 'pending' | 'approved' | 'editing';
}

export class AsistenBlueprint {
	createDefaults(): AsistenViewState {
		return {
			questionInput: '',
			autoReplyIdle: false,
			replyWhenOnline: false,
			personaText: '',
			boundariesText: '',
			draftStatus: 'pending'
		};
	}
}
