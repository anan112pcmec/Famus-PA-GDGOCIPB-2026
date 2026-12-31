import { Request } from '#lib/request/standard.ts';

export namespace MioModels {
  export type MediaData = {
    user_id: string | null;
    category: string | null;
    message_id: string | null;
    extension: string | null;
    presigned_url: string | null;
    media_url: string | null;
  };

  export class Media {
    user_id = $state<string | null>(null);
    category = $state<string | null>(null);
    message_id = $state<string | null>(null);
    extension = $state<string | null>(null);
    presigned_url = $state<string | null>(null);
    media_url = $state<string | null>(null);

    constructor(init?: Partial<MediaData> | null) {
      this.Assign(init);
    }

    static ToPlain = (init?: Partial<MediaData> | null): MediaData => ({
      user_id: init?.user_id === undefined ? null : init.user_id,
      category: init?.category === undefined ? null : init.category,
      message_id: init?.message_id === undefined ? null : init.message_id,
      extension: init?.extension === undefined ? null : init.extension,
      presigned_url: init?.presigned_url === undefined ? null : init.presigned_url,
      media_url: init?.media_url === undefined ? null : init.media_url,
    });

    public Assign(init?: Partial<MediaData> | null): void {
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.category = init?.category === undefined ? null : init.category;
      this.message_id = init?.message_id === undefined ? null : init.message_id;
      this.extension = init?.extension === undefined ? null : init.extension;
      this.presigned_url = init?.presigned_url === undefined ? null : init.presigned_url;
      this.media_url = init?.media_url === undefined ? null : init.media_url;
    }

    public toJSON(): MediaData {
      return Media.ToPlain(this);
    }

    static CoreApiEndpointName = (): string => {
      return 'media/objects';
    };

    public Get = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status, out } = await Request.SendJsonRequest<MediaData>(
        'GET',
        Request.BuildUrl('/' + Media.CoreApiEndpointName()),
        this.toJSON(),
        1,
        fetchFn,
      );
      if (status === 200) {
        const first: MediaData | undefined = out?.[0];
        this.Assign(first ?? null);
      }
      return status;
    };

    static GetMany = async (
      limit: number = 0,
      filter?: Partial<MediaData> | null,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: MediaData[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<MediaData>(
        'GET',
        Request.BuildUrl('/' + Media.CoreApiEndpointName()),
        Media.ToPlain(filter),
        limit,
        fetchFn,
      );
      return {
        out: (out ?? []).map((item) => Media.ToPlain(item)),
        status,
      };
    };

    public Post = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + Media.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Patch = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + Media.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };

    public Delete = async (fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + Media.CoreApiEndpointName()),
        this.toJSON(),
        0,
        fetchFn,
      );
      return status;
    };
  }
}
