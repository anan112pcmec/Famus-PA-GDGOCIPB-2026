let lastCount: number = 0;

export namespace ApplicationRGBluperint {
  export interface ModalQueueItem {
    id: number;
    element: HTMLElement;
    duration: number;
  }

  export class StateBlueprint {
    modal: boolean = $state(false);
    queue: Record<number, ModalQueueItem> = $state({});

    constructor() {
      this.modal = false;
      this.queue = {};
    }

    static Init = (): StateBlueprint => {
      return new StateBlueprint();
    };

    // Ambil urutan ID terkecil (FIFO) sebagai item aktif
    private get firstKey(): number | null {
      const keys = Object.keys(this.queue);
      if (keys.length === 0) return null;
      return Number(keys[0]);
    }

    // Getter agar +layout.svelte tetap baca item terdepan di antrean
    get element(): HTMLElement | null {
      const key = this.firstKey;
      return key === null ? null : (this.queue[key]?.element ?? null);
    }

    get duration(): number {
      const key = this.firstKey;
      return key === null ? 0 : (this.queue[key]?.duration ?? 0);
    }

    // Masukkan ke antrean & kembalikan id-nya agar pemanggil bisa mem-bypass Delete(id)
    Event = (el: HTMLElement, dur: number = 0): number => {
      lastCount += 1;
      const id = lastCount;

      this.queue = {
        ...this.queue,
        [id]: { id, element: el, duration: dur },
      };
      this.modal = true;

      return id;
    };

    // Hapus item tertentu berdasarkan id (aman dipanggil dari mana saja / di-bypass)
    Delete = (id: number): void => {
      if (!Object.prototype.hasOwnProperty.call(this.queue, id)) {
        return;
      }

      const next = { ...this.queue };
      delete next[id];
      this.queue = next;
      this.modal = Object.keys(next).length > 0;
    };

    // Tutup item saat ini (terdepan), lalu otomatis lanjut ke antrean berikutnya jika masih ada
    Close = (): void => {
      const key = this.firstKey;
      if (key !== null) {
        this.Delete(key);
      } else {
        this.modal = false;
      }
    };

    // Kosongkan semua antrean sekaligus
    ClearAll = (): void => {
      this.queue = {};
      this.modal = false;
    };
  }
}
