<script lang="ts">
  import { onMount, type Snippet } from 'svelte';
  import type { Action } from 'svelte/action';
  import { fade, scale } from 'svelte/transition';
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  import { BotWhatsappState, UsersDataState } from '#lib/state/global.svelte.ts';
  import { ModelsEnums } from '#lib/models/enums.ts';
  import { ApplicationRGState } from './state.svelte';

  let { children }: { children: Snippet } = $props();

  const currentPath = $derived(page.url.pathname.replace(/\/+$/, '') || '/');
  const isPairing = $derived(currentPath === '/pairing');
  const isFixedViewport = $derived(currentPath === '/chat' || currentPath === '/chat-ai');

  const navItems = $derived([
    { href: '/ringkasan', label: 'Ringkasan', active: currentPath === '/ringkasan' },
    { href: '/chat', label: 'Chat', active: currentPath === '/chat' },
    { href: '/relasi', label: 'Relasi', active: currentPath === '/relasi' },
    { href: '/keuangan', label: 'Keuangan', active: currentPath === '/keuangan' },
    {
      href: '/asisten',
      label: 'Asisten',
      active: currentPath === '/asisten' || currentPath === '/chat-ai',
    },
    { href: '/prompt', label: 'Prompt', active: currentPath === '/prompt' },
    {
      href: '/pengaturan',
      label: isPairing ? 'Atur' : 'Pengaturan',
      active: currentPath === '/pengaturan' || currentPath === '/kredensial',
    },
  ]);

  const AI_MODELS = ModelsEnums.ModelValues;
  const CHAT_TYPES = ModelsEnums.ChatTypeValues;
  const RELATION_TYPES = ModelsEnums.RelationLabelValues;

  let authReady = $state(false);

  $effect(() => {
    if (authReady && !UsersDataState.u?.id) {
      void goto('/');
    }
  });

  // Auto-close jika duration > 0; jika duration === 0 maka tetap terbuka sampai ditutup manual
  $effect(() => {
    const isOpen = ApplicationRGState.State.modal;
    const dur = ApplicationRGState.State.duration;
    void ApplicationRGState.State.element;

    if (!isOpen || dur <= 0) return;

    const timer = setTimeout(() => {
      ApplicationRGState.State.Close();
    }, dur);

    return () => {
      clearTimeout(timer);
    };
  });

  // Action untuk menempelkan HTMLElement ke dalam canvas modal
  const mountElement: Action<HTMLElement, HTMLElement | null> = (node, el) => {
    if (el) {
      node.replaceChildren(el);
    }

    return {
      update(nextEl) {
        if (nextEl) {
          node.replaceChildren(nextEl);
        } else {
          node.replaceChildren();
        }
      },
      destroy() {
        node.replaceChildren();
      },
    };
  };

  function handleKeydown(e: KeyboardEvent) {
    if (
      e.key === 'Escape' &&
      ApplicationRGState.State.modal &&
      ApplicationRGState.State.duration > 0
    ) {
      ApplicationRGState.State.Close();
    }
  }

  function isRecordEmpty(rec: Record<string, unknown> | null): boolean {
    return rec === null || Object.keys(rec).length === 0;
  }

  function setStatus(el: HTMLElement, text: string, isError = false) {
    const msg = el.querySelector<HTMLElement>('[data-status]');
    if (!msg) return;
    msg.textContent = text;
    msg.className = isError ? 'text-xs text-red-600' : 'text-xs text-murot-muted';
  }

  function setBusy(el: HTMLElement, busy: boolean) {
    el.querySelectorAll<HTMLButtonElement>('button').forEach((btn) => {
      btn.disabled = busy;
    });
  }

  function queueConsentModal(userId: string) {
    const el = document.createElement('div');
    el.className = 'flex flex-col gap-3';
    el.innerHTML = `
      <h2 class="text-base font-bold text-murot-ink">Persetujuan Kebijakan & Privasi</h2>
      <div class="max-h-40 overflow-y-auto rounded-lg border border-murot-border bg-murot-bg p-3 text-xs leading-relaxed text-murot-muted">
        Dengan mengaktifkan layanan Murot-SCA, Anda menyetujui bahwa pesan dan metadata yang Anda izinkan dapat diproses oleh asisten AI untuk keperluan pengawasan, klasifikasi, dan balasan otomatis sesuai pengaturan privasi Anda. Anda dapat membatalkan pairing atau menghapus akun kapan saja.
      </div>
      <label class="flex items-start gap-2 text-xs text-murot-ink">
        <input type="checkbox" name="agree" class="mt-0.5" />
        <span>Saya telah membaca dan menyetujui kebijakan penggunaan Murot-SCA.</span>
      </label>
      <p data-status class="text-xs text-murot-muted"></p>
      <div class="mt-1 flex justify-end gap-2">
        <button type="button" data-skip class="rounded-lg border border-murot-border px-3 py-1.5 text-xs font-medium text-murot-ink hover:bg-murot-surface-muted">
          Belum Setuju
        </button>
        <button type="button" data-save class="rounded-lg bg-murot-primary px-3 py-1.5 text-xs font-semibold text-white hover:opacity-90">
          Setuju & Lanjutkan
        </button>
      </div>
    `;

    const id = ApplicationRGState.State.Event(el, 0);

    const saveConsent = async (granted: boolean) => {
      setBusy(el, true);
      setStatus(el, 'Menyimpan...');
      const status = await UsersDataState.CreateConsentLog({
        user_id: userId,
        granted,
        changed_at: new Date().toISOString(),
        ip_address: UsersDataState.as?.ip_address ?? null,
      });
      if (status === 200 || status === 201) {
        ApplicationRGState.State.Delete(id);
      } else {
        setBusy(el, false);
        setStatus(el, `Gagal menyimpan persetujuan (${status}).`, true);
      }
    };

    el.querySelector('[data-save]')?.addEventListener('click', () => {
      const checked = el.querySelector<HTMLInputElement>('input[name="agree"]')?.checked ?? false;
      if (!checked) {
        setStatus(el, 'Centang persetujuan terlebih dahulu atau pilih Belum Setuju.', true);
        return;
      }
      void saveConsent(true);
    });

    el.querySelector('[data-skip]')?.addEventListener('click', () => {
      void saveConsent(false);
    });
  }

  function queueAICredentialModal(userId: string) {
    const el = document.createElement('div');
    el.className = 'flex flex-col gap-3';
    el.innerHTML = `
      <h2 class="text-base font-bold text-murot-ink">Kredensial AI</h2>
      <p class="text-xs text-murot-muted">Masukkan API Key Gemini dan tier Anda. Jika dilewati, data kosong akan dibuat otomatis.</p>
      <label class="flex flex-col gap-1 text-xs font-medium text-murot-ink">
        API Key Gemini
        <input type="password" name="api_key" placeholder="AIza..." class="rounded-lg border border-murot-border px-3 py-2 text-xs font-normal outline-none focus:border-murot-primary" />
      </label>
      <label class="flex flex-col gap-1 text-xs font-medium text-murot-ink">
        Tier
        <select name="tier" class="rounded-lg border border-murot-border bg-white px-3 py-2 text-xs font-normal outline-none focus:border-murot-primary">
          <option value="FREE">Free</option>
          <option value="ONE">Tier 1</option>
          <option value="TWO">Tier 2</option>
          <option value="THREE">Tier 3</option>
        </select>
      </label>
      <p data-status class="text-xs text-murot-muted"></p>
      <div class="mt-1 flex justify-end gap-2">
        <button type="button" data-skip class="rounded-lg border border-murot-border px-3 py-1.5 text-xs font-medium text-murot-ink hover:bg-murot-surface-muted">
          Lewati
        </button>
        <button type="button" data-save class="rounded-lg bg-murot-primary px-3 py-1.5 text-xs font-semibold text-white hover:opacity-90">
          Simpan
        </button>
      </div>
    `;

    const id = ApplicationRGState.State.Event(el, 0);

    const submit = async (skip: boolean) => {
      setBusy(el, true);
      setStatus(el, 'Menyimpan...');
      const apiKey =
        el.querySelector<HTMLInputElement>('input[name="api_key"]')?.value.trim() ?? '';
      const tier = el.querySelector<HTMLSelectElement>('select[name="tier"]')?.value ?? 'FREE';

      const status = await UsersDataState.CreateUserAICredential(
        skip
          ? { user_id: userId, gemini_api_key_enc: '' }
          : {
              user_id: userId,
              gemini_api_key_enc: btoa(apiKey),
              tier,
            },
      );

      if (status === 200 || status === 201) {
        ApplicationRGState.State.Delete(id);
      } else {
        setBusy(el, false);
        setStatus(el, `Gagal menyimpan kredensial (${status}).`, true);
      }
    };

    el.querySelector('[data-save]')?.addEventListener('click', () => void submit(false));
    el.querySelector('[data-skip]')?.addEventListener('click', () => void submit(true));
  }

  function queueModelPreferenceModal(userId: string) {
    const modelOptions = AI_MODELS.map((m) => `<option value="${m}">${m}</option>`).join('');
    const el = document.createElement('div');
    el.className = 'flex flex-col gap-3';
    el.innerHTML = `
      <h2 class="text-base font-bold text-murot-ink">Preferensi Model AI</h2>
      <p class="text-xs text-murot-muted">Pilih model untuk setiap tugas analisis AI.</p>
      <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
        <label class="flex flex-col gap-1 text-xs font-medium text-murot-ink">
          Analisis Teks
          <select name="text_analyze" class="rounded-lg border border-murot-border bg-white px-2.5 py-1.5 text-xs font-normal">${modelOptions}</select>
        </label>
        <label class="flex flex-col gap-1 text-xs font-medium text-murot-ink">
          Analisis Media
          <select name="media_analyze" class="rounded-lg border border-murot-border bg-white px-2.5 py-1.5 text-xs font-normal">${modelOptions}</select>
        </label>
        <label class="flex flex-col gap-1 text-xs font-medium text-murot-ink">
          Ringkasan
          <select name="summarize_analyze" class="rounded-lg border border-murot-border bg-white px-2.5 py-1.5 text-xs font-normal">${modelOptions}</select>
        </label>
        <label class="flex flex-col gap-1 text-xs font-medium text-murot-ink">
          Balas Chat
          <select name="respond_chat" class="rounded-lg border border-murot-border bg-white px-2.5 py-1.5 text-xs font-normal">${modelOptions}</select>
        </label>
        <label class="flex flex-col gap-1 text-xs font-medium text-murot-ink sm:col-span-2">
          Analisis Kontak
          <select name="contact_analyze" class="rounded-lg border border-murot-border bg-white px-2.5 py-1.5 text-xs font-normal">${modelOptions}</select>
        </label>
      </div>
      <p data-status class="text-xs text-murot-muted"></p>
      <div class="mt-1 flex justify-end gap-2">
        <button type="button" data-skip class="rounded-lg border border-murot-border px-3 py-1.5 text-xs font-medium text-murot-ink hover:bg-murot-surface-muted">
          Lewati
        </button>
        <button type="button" data-save class="rounded-lg bg-murot-primary px-3 py-1.5 text-xs font-semibold text-white hover:opacity-90">
          Simpan
        </button>
      </div>
    `;

    const id = ApplicationRGState.State.Event(el, 0);

    const submit = async (skip: boolean) => {
      setBusy(el, true);
      setStatus(el, 'Menyimpan...');
      const getVal = (name: string) =>
        el.querySelector<HTMLSelectElement>(`select[name="${name}"]`)?.value ?? AI_MODELS[0];

      const status = await UsersDataState.CreateUserModelPreference(
        skip
          ? {
              user_id: userId,
              text_analyze: AI_MODELS[0],
              media_analyze: AI_MODELS[1],
              summarize_analyze: AI_MODELS[2],
              respond_chat: AI_MODELS[4],
              contact_analyze: AI_MODELS[5],
            }
          : {
              user_id: userId,
              text_analyze: getVal('text_analyze'),
              media_analyze: getVal('media_analyze'),
              summarize_analyze: getVal('summarize_analyze'),
              respond_chat: getVal('respond_chat'),
              contact_analyze: getVal('contact_analyze'),
            },
      );

      if (status === 200 || status === 201) {
        ApplicationRGState.State.Delete(id);
      } else {
        setBusy(el, false);
        setStatus(el, `Gagal menyimpan preferensi model (${status}).`, true);
      }
    };

    el.querySelector('[data-save]')?.addEventListener('click', () => void submit(false));
    el.querySelector('[data-skip]')?.addEventListener('click', () => void submit(true));
  }

  function queueConstraintPromptModal(userId: string) {
    const el = document.createElement('div');
    el.className = 'flex flex-col gap-3';
    el.innerHTML = `
      <h2 class="text-base font-bold text-murot-ink">Prompt Batasan (Constraint Prompt)</h2>
      <p class="text-xs text-murot-muted">Opsional. Jika dilewati, record kosong akan dibuat otomatis di database.</p>
      <label class="flex flex-col gap-1 text-xs font-medium text-murot-ink">
        Prompt Level Ancaman
        <textarea name="threat_level_prompt" rows="2" placeholder="Aturan penentuan urgensi/ancaman..." class="rounded-lg border border-murot-border px-3 py-2 text-xs font-normal outline-none focus:border-murot-primary"></textarea>
      </label>
      <label class="flex flex-col gap-1 text-xs font-medium text-murot-ink">
        Prompt Tipe Chat
        <textarea name="chat_type_prompt" rows="2" placeholder="Aturan klasifikasi tipe chat..." class="rounded-lg border border-murot-border px-3 py-2 text-xs font-normal outline-none focus:border-murot-primary"></textarea>
      </label>
      <label class="flex flex-col gap-1 text-xs font-medium text-murot-ink">
        Prompt Transaksi
        <textarea name="transaction_prompt" rows="2" placeholder="Aturan deteksi transaksi..." class="rounded-lg border border-murot-border px-3 py-2 text-xs font-normal outline-none focus:border-murot-primary"></textarea>
      </label>
      <p data-status class="text-xs text-murot-muted"></p>
      <div class="mt-1 flex justify-end gap-2">
        <button type="button" data-skip class="rounded-lg border border-murot-border px-3 py-1.5 text-xs font-medium text-murot-ink hover:bg-murot-surface-muted">
          Lewati
        </button>
        <button type="button" data-save class="rounded-lg bg-murot-primary px-3 py-1.5 text-xs font-semibold text-white hover:opacity-90">
          Simpan
        </button>
      </div>
    `;

    const id = ApplicationRGState.State.Event(el, 0);

    const submit = async (skip: boolean) => {
      setBusy(el, true);
      setStatus(el, 'Menyimpan...');
      const getVal = (name: string) =>
        el.querySelector<HTMLTextAreaElement>(`textarea[name="${name}"]`)?.value.trim() ?? '';

      const status = await UsersDataState.CreateUserConstraintPrompt(
        skip
          ? {
              user_id: userId,
              threat_level_prompt: null,
              chat_type_prompt: null,
              transaction_prompt: null,
            }
          : {
              user_id: userId,
              threat_level_prompt: getVal('threat_level_prompt') || null,
              chat_type_prompt: getVal('chat_type_prompt') || null,
              transaction_prompt: getVal('transaction_prompt') || null,
            },
      );

      if (status === 200 || status === 201) {
        ApplicationRGState.State.Delete(id);
      } else {
        setBusy(el, false);
        setStatus(el, `Gagal menyimpan prompt (${status}).`, true);
      }
    };

    el.querySelector('[data-save]')?.addEventListener('click', () => void submit(false));
    el.querySelector('[data-skip]')?.addEventListener('click', () => void submit(true));
  }

  function queuePreferredChatModal(userId: string) {
    const el = document.createElement('div');
    el.className = 'flex flex-col gap-3';
    el.innerHTML = `
      <h2 class="text-base font-bold text-murot-ink">Preferensi Tipe Chat</h2>
      <p class="text-xs text-murot-muted">Tambahkan tipe chat prioritas Anda. Jika dilewati, akan dibiarkan kosong.</p>
      <div class="grid grid-cols-3 gap-2">
        <label class="col-span-2 flex flex-col gap-1 text-xs font-medium text-murot-ink">
          Tipe Chat
          <select name="chat_type" class="rounded-lg border border-murot-border bg-white px-3 py-2 text-xs font-normal outline-none focus:border-murot-primary">
            ${CHAT_TYPES.map((type) => `<option value="${type}">${type}</option>`).join('')}
          </select>
        </label>
        <label class="flex flex-col gap-1 text-xs font-medium text-murot-ink">
          Bobot
          <input type="number" name="weight" value="1" min="0" step="1" class="rounded-lg border border-murot-border px-3 py-2 text-xs font-normal outline-none focus:border-murot-primary" />
        </label>
      </div>
      <p data-status class="text-xs text-murot-muted"></p>
      <div class="mt-1 flex justify-end gap-2">
        <button type="button" data-skip class="rounded-lg border border-murot-border px-3 py-1.5 text-xs font-medium text-murot-ink hover:bg-murot-surface-muted">
          Lewati
        </button>
        <button type="button" data-save class="rounded-lg bg-murot-primary px-3 py-1.5 text-xs font-semibold text-white hover:opacity-90">
          Simpan
        </button>
      </div>
    `;

    const id = ApplicationRGState.State.Event(el, 0);

    el.querySelector('[data-save]')?.addEventListener('click', async () => {
      const chatType = el.querySelector<HTMLSelectElement>('select[name="chat_type"]')?.value ?? '';
      const weightVal = Number(
        el.querySelector<HTMLInputElement>('input[name="weight"]')?.value ?? '1',
      );
      if (!chatType) {
        setStatus(el, 'Isi tipe chat terlebih dahulu atau klik Lewati.', true);
        return;
      }

      setBusy(el, true);
      setStatus(el, 'Menyimpan...');
      const status = await UsersDataState.CreateUserPreferredChatType({
        user_id: userId,
        chat_type: chatType,
        weight: Number.isFinite(weightVal) ? weightVal : 1,
      });

      if (status === 200 || status === 201) {
        ApplicationRGState.State.Delete(id);
      } else {
        setBusy(el, false);
        setStatus(el, `Gagal menyimpan tipe chat (${status}).`, true);
      }
    });

    el.querySelector('[data-skip]')?.addEventListener('click', () => {
      ApplicationRGState.State.Delete(id);
    });
  }

  function queuePreferredRelationModal(userId: string) {
    const el = document.createElement('div');
    el.className = 'flex flex-col gap-3';
    el.innerHTML = `
      <h2 class="text-base font-bold text-murot-ink">Preferensi Tipe Relasi</h2>
      <p class="text-xs text-murot-muted">Tambahkan tipe relasi prioritas Anda. Jika dilewati, akan dibiarkan kosong.</p>
      <div class="grid grid-cols-3 gap-2">
        <label class="col-span-2 flex flex-col gap-1 text-xs font-medium text-murot-ink">
          Tipe Relasi
          <select name="relation_type" class="rounded-lg border border-murot-border bg-white px-3 py-2 text-xs font-normal outline-none focus:border-murot-primary">
            ${RELATION_TYPES.map((type) => `<option value="${type}">${type}</option>`).join('')}
          </select>
        </label>
        <label class="flex flex-col gap-1 text-xs font-medium text-murot-ink">
          Bobot
          <input type="number" name="weight" value="1" min="0" step="1" class="rounded-lg border border-murot-border px-3 py-2 text-xs font-normal outline-none focus:border-murot-primary" />
        </label>
      </div>
      <p data-status class="text-xs text-murot-muted"></p>
      <div class="mt-1 flex justify-end gap-2">
        <button type="button" data-skip class="rounded-lg border border-murot-border px-3 py-1.5 text-xs font-medium text-murot-ink hover:bg-murot-surface-muted">
          Lewati
        </button>
        <button type="button" data-save class="rounded-lg bg-murot-primary px-3 py-1.5 text-xs font-semibold text-white hover:opacity-90">
          Simpan
        </button>
      </div>
    `;

    const id = ApplicationRGState.State.Event(el, 0);

    el.querySelector('[data-save]')?.addEventListener('click', async () => {
      const relationType =
        el.querySelector<HTMLSelectElement>('select[name="relation_type"]')?.value ?? '';
      const weightVal = Number(
        el.querySelector<HTMLInputElement>('input[name="weight"]')?.value ?? '1',
      );
      if (!relationType) {
        setStatus(el, 'Isi tipe relasi terlebih dahulu atau klik Lewati.', true);
        return;
      }

      setBusy(el, true);
      setStatus(el, 'Menyimpan...');
      const status = await UsersDataState.CreateUserPreferredRelationType({
        user_id: userId,
        relation_type: relationType,
        weight: Number.isFinite(weightVal) ? weightVal : 1,
      });

      if (status === 200 || status === 201) {
        ApplicationRGState.State.Delete(id);
      } else {
        setBusy(el, false);
        setStatus(el, `Gagal menyimpan tipe relasi (${status}).`, true);
      }
    });

    el.querySelector('[data-skip]')?.addEventListener('click', () => {
      ApplicationRGState.State.Delete(id);
    });
  }

  function queuePrivacyExclusionModal(userId: string) {
    const relationOptions = [
      'FRIEND',
      'FAMILY',
      'PARTNER',
      'WORK_PARTNER',
      'PRODUCTIVE',
      'TRANSACTIONAL',
      'UNKNOWN',
    ];

    const el = document.createElement('div');
    el.className = 'flex flex-col gap-3';
    el.innerHTML = `
      <h2 class="text-base font-bold text-murot-ink">Pengecualian Privasi Relasi</h2>
      <p class="text-xs text-murot-muted">Pilih relasi yang dikecualikan dari pengawasan AI. Jika dilewati, akan dibiarkan kosong.</p>
      <label class="flex flex-col gap-1 text-xs font-medium text-murot-ink">
        Relasi yang Dikecualikan
        <select name="relation" class="rounded-lg border border-murot-border bg-white px-3 py-2 text-xs font-normal outline-none focus:border-murot-primary">
          ${relationOptions.map((type) => `<option value="${type}">${type}</option>`).join('')}
        </select>
      </label>
      <p data-status class="text-xs text-murot-muted"></p>
      <div class="mt-1 flex justify-end gap-2">
        <button type="button" data-skip class="rounded-lg border border-murot-border px-3 py-1.5 text-xs font-medium text-murot-ink hover:bg-murot-surface-muted">
          Lewati
        </button>
        <button type="button" data-save class="rounded-lg bg-murot-primary px-3 py-1.5 text-xs font-semibold text-white hover:opacity-90">
          Simpan
        </button>
      </div>
    `;

    const id = ApplicationRGState.State.Event(el, 0);

    el.querySelector('[data-save]')?.addEventListener('click', async () => {
      const relation = el.querySelector<HTMLSelectElement>('select[name="relation"]')?.value ?? '';
      if (!relation) {
        setStatus(el, 'Pilih relasi terlebih dahulu atau klik Lewati.', true);
        return;
      }

      setBusy(el, true);
      setStatus(el, 'Menyimpan...');
      const status = await UsersDataState.CreatePrivacyRelationExclusion({
        user_id: userId,
        relation,
      });

      if (status === 200 || status === 201) {
        ApplicationRGState.State.Delete(id);
      } else {
        setBusy(el, false);
        setStatus(el, `Gagal menyimpan pengecualian privasi (${status}).`, true);
      }
    });

    el.querySelector('[data-skip]')?.addEventListener('click', () => {
      ApplicationRGState.State.Delete(id);
    });
  }

  onMount(async () => {
    const userId = UsersDataState.u?.id;
    if (!userId) {
      await goto('/');
      return;
    }

    // 1. user_settings: wajib buat record default di DB jika kosong
    if (UsersDataState.us === null) {
      const status = await UsersDataState.CreateUserSettings({
        user_id: userId,
        capture_images: false,
        capture_documents: false,
        capture_audio: false,
        capture_video: false,
        track_transactions: false,
        monitoring_type: 'SAFE_WELL_MONITORING',
        reply_when_online: false,
        auto_reply_enabled: false,
        idle_persona_description: null,
        idle_persona_style: null,
        idle_persona_boundaries: null,
        threat_sensitivity: 'MEDIUM',
        dashboard_preferences: {},
      });
      if (status !== 200 && status !== 201) {
        const el = document.createElement('div');
        el.className = 'flex flex-col gap-3';
        el.innerHTML = `
          <h2 class="text-base font-bold text-murot-ink">Pengaturan awal belum tersimpan</h2>
          <p class="text-xs text-murot-muted">Data pengaturan wajib dibuat sebelum aplikasi dapat digunakan.</p>
          <p data-status class="text-xs text-red-600">Gagal menyimpan pengaturan (${status}).</p>
          <button type="button" data-retry class="rounded-lg bg-murot-primary px-3 py-2 text-xs font-semibold text-white hover:opacity-90">Coba lagi</button>
        `;
        ApplicationRGState.State.Event(el, 0);
        el.querySelector('[data-retry]')?.addEventListener('click', async () => {
          setBusy(el, true);
          setStatus(el, 'Menyimpan...');
          const retryStatus = await UsersDataState.CreateUserSettings({
            user_id: userId,
            capture_images: false,
            capture_documents: false,
            capture_audio: false,
            capture_video: false,
            track_transactions: false,
            monitoring_type: 'SAFE_WELL_MONITORING',
            reply_when_online: false,
            auto_reply_enabled: false,
            idle_persona_description: null,
            idle_persona_style: null,
            idle_persona_boundaries: null,
            threat_sensitivity: 'MEDIUM',
            dashboard_preferences: {},
          });
          if (retryStatus === 200 || retryStatus === 201) {
            ApplicationRGState.State.Close();
          } else {
            setBusy(el, false);
            setStatus(el, `Gagal menyimpan pengaturan (${retryStatus}).`, true);
          }
        });
      }
    }

    // 2. consent_logs: wajib tampilkan kebijakan & simpan ke DB
    if (UsersDataState.cl === null) {
      queueConsentModal(userId);
    }

    // 3. user_ai_credentials: modal, jika dilewati tetap create record dengan user_id
    if (UsersDataState.uac === null) {
      queueAICredentialModal(userId);
    }

    // 4. user_model_preference: modal, jika dilewati tetap create record dengan user_id
    if (UsersDataState.ump === null) {
      queueModelPreferenceModal(userId);
    }

    // 5. user_constraint_prompt: modal, jika dilewati tetap create record field kosong
    if (UsersDataState.ucp === null) {
      queueConstraintPromptModal(userId);
    }

    // 6. user_preferred_chat_types: modal, jika dilewati biarkan kosong
    if (isRecordEmpty(UsersDataState.upct)) {
      queuePreferredChatModal(userId);
    }

    // 7. user_preferred_relation_types: modal, jika dilewati biarkan kosong
    if (isRecordEmpty(UsersDataState.uprt)) {
      queuePreferredRelationModal(userId);
    }

    // 8. privacy_relation_exclusions: modal, jika dilewati biarkan kosong
    if (isRecordEmpty(UsersDataState.pre)) {
      queuePrivacyExclusionModal(userId);
    }

    authReady = true;
  });
</script>

<svelte:window onkeydown={handleKeydown} />

{#if authReady}
  {#if ApplicationRGState.State.modal}
    <!-- Backdrop -->
    <div
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4 backdrop-blur-xs"
      transition:fade={{ duration: 150 }}
      role="dialog"
      aria-modal="true"
      tabindex="-1"
      onclick={(e) => {
        if (e.target === e.currentTarget && ApplicationRGState.State.duration > 0) {
          ApplicationRGState.State.Close();
        }
      }}
      onkeydown={(e) => {
        if (e.key === 'Escape' && ApplicationRGState.State.duration > 0) {
          ApplicationRGState.State.Close();
        }
      }}
    >
      <!-- Modal Canvas -->
      <div
        class="relative max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-2xl border border-murot-border bg-murot-bg p-6 text-murot-ink shadow-2xl"
        transition:scale={{ duration: 150, start: 0.96 }}
      >
        {#if ApplicationRGState.State.duration > 0}
          <button
            type="button"
            onclick={() => ApplicationRGState.State.Close()}
            aria-label="Tutup modal"
            class="absolute top-3 right-3 rounded-lg p-1.5 text-murot-muted transition hover:bg-murot-surface-muted hover:text-murot-ink"
          >
            <svg
              class="h-5 w-5"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <path d="M18 6 6 18" />
              <path d="m6 6 12 12" />
            </svg>
          </button>
        {/if}

        <!-- Container untuk HTMLElement dari ApplicationRGState.State.element -->
        <div class="pt-1" use:mountElement={ApplicationRGState.State.element}></div>
      </div>
    </div>
  {/if}

  <div
    class="flex min-h-screen w-full flex-row bg-murot-bg font-sans text-murot-ink {isFixedViewport
      ? 'h-screen overflow-hidden'
      : ''}"
  >
    <nav
      aria-label="Navigasi aplikasi"
      class="box-border flex w-[180px] flex-none flex-col gap-1 border-r border-murot-border bg-white px-3 py-5 md:w-[205px]"
    >
      <a
        href="/pairing"
        class="px-3 pb-3 text-[16px] font-bold text-murot-ink no-underline hover:text-murot-ink"
      >
        Murot-SCA
      </a>

      {#each navItems as item (item.href)}
        <a href={item.href} class={item.active ? 'murot-nav-link active' : 'murot-nav-link'}>
          {item.label}
        </a>
      {/each}

      <div
        class="mt-auto flex flex-col gap-1 border-t border-murot-surface-muted p-3 text-[11px] text-murot-muted"
      >
        <a
          href="/pairing"
          class="font-bold no-underline {BotWhatsappState.isPaired() ||
          UsersDataState.bs?.status === 'PAIRED'
            ? 'text-murot-primary hover:text-murot-primary'
            : 'text-murot-warn hover:text-murot-warn'}"
        >
          ● {BotWhatsappState.isPaired() || UsersDataState.bs?.status === 'PAIRED'
            ? 'Paired'
            : 'Unpaired'}
        </a>
        <span class="truncate" title={UsersDataState.u?.email ?? ''}>
          {UsersDataState.u?.display_name ?? UsersDataState.u?.email ?? ''}
        </span>
      </div>
    </nav>

    <main class="flex min-h-0 min-w-0 flex-1 flex-col {isFixedViewport ? 'overflow-hidden' : ''}">
      {@render children()}
    </main>
  </div>
{/if}
