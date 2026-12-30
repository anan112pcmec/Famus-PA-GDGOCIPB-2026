import { Request } from '#lib/request/standard.ts';

export namespace MioModels {
  export class Media {
    user_id!: string | null;
    category!: string | null;
    message_id!: string | null;
    extension!: string | null;
    presigned_url!: string | null;
    media_url!: string | null;

    constructor(init?: Partial<Media> | null) {
      this.user_id = init?.user_id === undefined ? null : init.user_id;
      this.category = init?.category === undefined ? null : init.category;
      this.message_id = init?.message_id === undefined ? null : init.message_id;
      this.extension = init?.extension === undefined ? null : init.extension;
      this.presigned_url = init?.presigned_url === undefined ? null : init.presigned_url;
      this.media_url = init?.media_url === undefined ? null : init.media_url;
    }

    static CoreApiEndpointName = (): string => {
      return 'media/objects';
    };

    public Get = async (
      limit?: number,
      fetchFn: typeof fetch = fetch,
    ): Promise<{ out: Media[]; status: number }> => {
      const { status, out } = await Request.SendJsonRequest<Media>(
        'GET',
        Request.BuildUrl('/' + Media.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return {
        out: out.map((item) => new Media(item)),
        status,
      };
    };

    public Post = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'POST',
        Request.BuildUrl('/' + Media.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Patch = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'PATCH',
        Request.BuildUrl('/' + Media.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };

    public Delete = async (limit?: number, fetchFn: typeof fetch = fetch): Promise<number> => {
      const { status } = await Request.SendJsonRequest<unknown>(
        'DELETE',
        Request.BuildUrl('/' + Media.CoreApiEndpointName()),
        this,
        limit,
        fetchFn,
      );
      return status;
    };
  }
}
