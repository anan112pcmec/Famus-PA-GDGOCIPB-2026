<script lang="ts">
  import { goto } from '$app/navigation';
  import type { PageProps } from './$types';
  import { BotWhatsappState, MessagesChat, UsersDataState } from '#lib/state/global.svelte.ts';
  import { ApplicationRGState } from '../state.svelte';
  import { PengaturanPageState } from './state.svelte';
  import { page } from '$app/state';
  import type { PgModels } from '#lib/models/models_pg.svelte.ts';

  let { data }: PageProps = $props();
  const pageState = new PengaturanPageState();
  let statusMessage = $state('');

  const u = UsersDataState.u;
  const us = UsersDataState.us;
  if (u) {
    pageState.form.displayName = u.display_name ?? '';
    pageState.form.email = u.email ?? '';
    pageState.form.phone = u.phone_number ?? '';
  }
  if (us) {
    pageState.form.izinFoto = us.capture_images === true;
    pageState.form.izinVideo = us.capture_video === true;
    pageState.form.izinDokumen = us.capture_documents === true;
    pageState.form.izinRekaman = us.capture_audio === true;
    pageState.form.catatTransaksi = us.track_transactions === true;
    pageState.form.sensitivity =
      us.threat_sensitivity === 'HIGH'
        ? 'Tinggi'
        : us.threat_sensitivity === 'LOW'
          ? 'Rendah'
          : 'Sedang';
  }
  pageState.form.chatWeights = Object.values(UsersDataState.upct ?? {})
    .filter((item) => item.chat_type !== null)
    .map((item) => ({ key: item.chat_type ?? '', value: item.weight ?? 0 }));
  pageState.form.relationWeights = Object.values(UsersDataState.uprt ?? {})
    .filter((item) => item.relation_type !== null)
    .map((item) => ({ key: item.relation_type ?? '', value: item.weight ?? 0 }));
  const pre = UsersDataState.pre;
  if (pre !== null) {
    pageState.form.relationExclusion.forEach((item) => {
      item.exclusion = pre[item.relation] != null;
    });
  }
  async function saveProfile() {
    const status = await UsersDataState.UpdateUsers({
      id: UsersDataState.u?.id,
      display_name: pageState.form.displayName.trim(),
      email: pageState.form.email.trim(),
      phone_number: pageState.form.phone.trim(),
    });
    statusMessage =
      status === 200 ? 'Profil berhasil disimpan.' : `Gagal menyimpan profil (${status}).`;
  }

  async function saveSettings() {
    const sensitivity =
      pageState.form.sensitivity === 'Tinggi'
        ? 'HIGH'
        : pageState.form.sensitivity === 'Rendah'
          ? 'LOW'
          : 'MEDIUM';
    const settingsStatus = await UsersDataState.UpdateUserSettings({
      user_id: UsersDataState.u?.id,
      capture_images: pageState.form.izinFoto,
      capture_video: pageState.form.izinVideo,
      capture_documents: pageState.form.izinDokumen,
      capture_audio: pageState.form.izinRekaman,
      track_transactions: pageState.form.catatTransaksi,
      threat_sensitivity: sensitivity,
    });
    if (settingsStatus !== 200) {
      statusMessage = `Gagal menyimpan pengaturan (${settingsStatus}).`;
      return;
    }
    const preferenceStatuses = await Promise.all([
      ...pageState.form.chatWeights.map((item) =>
        UsersDataState.UpdateUserPreferredChatType({
          user_id: UsersDataState.u?.id,
          chat_type: item.key,
          weight: item.value,
        }),
      ),
      ...pageState.form.relationWeights.map((item) =>
        UsersDataState.UpdateUserPreferredRelationType({
          user_id: UsersDataState.u?.id,
          relation_type: item.key,
          weight: item.value,
        }),
      ),
    ]);
    const failedStatus = preferenceStatuses.find((status) => status !== 200);
    statusMessage =
      failedStatus === undefined
        ? 'Pengaturan berhasil disimpan.'
        : `Sebagian bobot preferensi gagal disimpan (${failedStatus}).`;
  }

  async function logoutAccount() {
    await UsersDataState.AuthLogout();
    BotWhatsappState.Reset();
    MessagesChat.Reset();
    ApplicationRGState.State.ClearAll();
  }

  async function disconnectPairing() {
    if (UsersDataState.bs?.id) {
      await UsersDataState.UpdateBotSession({
        id: UsersDataState.bs.id,
        status: 'UNPAIRED',
      });
    }
  }

  // UserPrefferedChat -- Start

  function GetKeBobotKepentinganChat(key: string): number {
    const found = pageState.form.chatWeights.find((k) => k.key === key);
    return found ? found.value : 0;
  }

  function BindKeBobotKepentinganChat(key: string, value: number) {
    const found = pageState.form.chatWeights.find((k) => k.key === key);
    if (found) {
      found.value = value;
    } else {
      pageState.form.chatWeights.push({ key, value });
    }
  }

  async function saveChatWeights() {
    const userId = UsersDataState.u?.id;
    if (!userId) {
      statusMessage = 'User belum login.';
      return;
    }

    const statuses = await Promise.all(
      pageState.form.chatWeights.map(async (item) => {
        const payload = {
          user_id: userId,
          chat_type: item.key,
          weight: Number(item.value) || 0,
        };

        const updateStatus = await UsersDataState.UpdateUserPreferredChatType(payload);
        if (updateStatus === 404) {
          return await UsersDataState.CreateUserPreferredChatType(payload);
        }
        return updateStatus;
      }),
    );

    const failedStatus = statuses.find((s) => s !== 200 && s !== 201);
    statusMessage =
      failedStatus === undefined
        ? 'Bobot kepentingan chat berhasil disimpan.'
        : `Sebagian bobot kepentingan chat gagal disimpan (${failedStatus}).`;
  }

  // UserPrefferedChat -- END

  // UserPrefferedRelation -- Start

  function GetKeBobotKepentinganRelation(key: string): number {
    const found = pageState.form.relationWeights.find((k) => k.key === key);
    return found ? found.value : 0;
  }

  function BindKeBobotKepentinganRelation(key: string, value: number) {
    const found = pageState.form.relationWeights.find((k) => k.key === key);
    if (found) {
      found.value = value;
    } else {
      pageState.form.relationWeights.push({ key, value });
    }
  }

  async function saveRelationWeights() {
    const userId = UsersDataState.u?.id;
    if (!userId) {
      statusMessage = 'User belum login.';
      return;
    }

    const statuses = await Promise.all(
      pageState.form.relationWeights.map(async (item) => {
        const payload = {
          user_id: userId,
          relation_type: item.key,
          weight: Number(item.value) || 0,
        };

        const updateStatus = await UsersDataState.UpdateUserPreferredRelationType(payload);
        if (updateStatus === 404) {
          return await UsersDataState.CreateUserPreferredRelationType(payload);
        }
        return updateStatus;
      }),
    );

    const failedStatus = statuses.find((s) => s !== 200 && s !== 201);
    statusMessage =
      failedStatus === undefined
        ? 'Bobot kepentingan chat berhasil disimpan.'
        : `Sebagian bobot kepentingan chat gagal disimpan (${failedStatus}).`;
  }

  // UserPrefferedRelation -- End

  // UserSettings -- Start

  async function savePrivacySettings() {
    const userId = UsersDataState.u?.id;
    if (!userId) {
      statusMessage = 'User belum login.';
      return;
    }

    if (pageState.form.catatTransaksi && !pageState.form.izinFoto && !pageState.form.izinDokumen) {
      statusMessage = 'Catat transaksi membutuhkan izin media foto atau dokumen.';
      return;
    }

    const payload = {
      user_id: userId,
      capture_images: pageState.form.izinFoto,
      capture_video: pageState.form.izinVideo,
      capture_documents: pageState.form.izinDokumen,
      capture_audio: pageState.form.izinRekaman,
      track_transactions: pageState.form.catatTransaksi,
    };

    let status = await UsersDataState.UpdateUserSettings(payload);
    if (status === 404) {
      status = await UsersDataState.CreateUserSettings(payload);
    }

    statusMessage =
      status === 200 || status === 201
        ? 'Pengaturan privasi berhasil disimpan.'
        : `Gagal menyimpan pengaturan privasi (${status}).`;

    // Privacy Relation Exclusions -- Start
  }

  async function savePrivacyRelationsExclusions() {
    const userId = UsersDataState.u?.id;
    if (!userId) {
      statusMessage = 'User belum login.';
      return;
    }

    const pre = UsersDataState.pre ?? {};
    let lastStatus = 200;

    for (const item of pageState.form.relationExclusion) {
      const existing = pre[item.relation];

      if (item.exclusion && existing == null) {
        lastStatus = await UsersDataState.CreatePrivacyRelationExclusion({
          user_id: userId,
          relation: item.relation,
        });
        if (lastStatus !== 200 && lastStatus !== 201) break;
      } else if (!item.exclusion && existing != null) {
        lastStatus = await UsersDataState.DeletePrivacyRelationExclusion({
          id: existing.id,
          user_id: userId,
          relation: item.relation,
        });
        if (lastStatus !== 200 && lastStatus !== 204) break;
      }
    }

    statusMessage =
      lastStatus === 200 || lastStatus === 201 || lastStatus === 204
        ? 'Pengaturan privasi berhasil disimpan.'
        : `Gagal menyimpan pengaturan privasi (${lastStatus}).`;
  }
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<div class="flex min-w-0 flex-1 flex-col gap-3.5 p-6">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <h1 class="m-0 text-[24px] font-bold">Pengaturan</h1>
    <span class="text-[13px] text-murot-muted">
      ● WhatsApp {UsersDataState.bs?.status ?? 'belum terhubung'}
    </span>
  </div>
  {#if statusMessage}
    <p role="status" class="m-0 text-[13px] text-murot-muted">{statusMessage}</p>
  {/if}

  <div class="grid grid-cols-3 items-start gap-3.5">
    <!-- Column 1 -->
    <div class="flex min-w-0 flex-col gap-2.5">
      <div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
        <b class="font-bold">Profil</b>
        <span class="text-[13px] text-murot-muted">Data akun yang kamu pakai untuk masuk.</span>
        <div class="flex flex-col gap-1">
          <span class="text-[13px] font-semibold">Nama tampilan</span>
          <input
            type="text"
            aria-label="Nama tampilan"
            class="murot-input"
            bind:value={pageState.form.displayName}
          />
        </div>
        <div class="flex flex-col gap-1">
          <span class="text-[13px] font-semibold">Email</span>
          <input
            type="email"
            aria-label="Email"
            class="murot-input"
            bind:value={pageState.form.email}
          />
        </div>
        <div class="flex flex-col gap-1">
          <span class="text-[13px] font-semibold">Nomor telepon</span>
          <input
            type="tel"
            aria-label="Nomor telepon"
            class="murot-input"
            bind:value={pageState.form.phone}
          />
        </div>
        <span class="text-[12px] text-murot-muted">
          Email dan nomor baru perlu diverifikasi dengan kode.
        </span>
        <button type="button" class="murot-btn murot-btn-primary" onclick={saveProfile}>
          Simpan profil
        </button>
      </div>

      <div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
        <b class="font-bold">Privasi</b>
        <a href="/relasi" class="murot-btn murot-btn-secondary">Kelola pengecualian</a>
        <span class="text-[13px] text-murot-muted">Semua izin mati secara bawaan.</span>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="text-[13px] text-murot-ink">Izin media foto</span>
          <label class="inline-flex min-h-[32px] cursor-pointer items-center gap-1.5 text-[12px]">
            <input
              type="checkbox"
              aria-label="Izin media foto"
              bind:checked={pageState.form.izinFoto}
            />
            {pageState.form.izinFoto ? 'Nyala' : 'Mati'}
          </label>
        </div>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="text-[13px] text-murot-ink">Izin media video</span>
          <label class="inline-flex min-h-[32px] cursor-pointer items-center gap-1.5 text-[12px]">
            <input
              type="checkbox"
              aria-label="Izin media video"
              bind:checked={pageState.form.izinVideo}
            />
            {pageState.form.izinVideo ? 'Nyala' : 'Mati'}
          </label>
        </div>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="text-[13px] text-murot-ink">Izin media dokumen</span>
          <label class="inline-flex min-h-[32px] cursor-pointer items-center gap-1.5 text-[12px]">
            <input
              type="checkbox"
              aria-label="Izin media dokumen"
              bind:checked={pageState.form.izinDokumen}
            />
            {pageState.form.izinDokumen ? 'Nyala' : 'Mati'}
          </label>
        </div>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="text-[13px] text-murot-ink">Izin media rekaman</span>
          <label class="inline-flex min-h-[32px] cursor-pointer items-center gap-1.5 text-[12px]">
            <input
              type="checkbox"
              aria-label="Izin media rekaman"
              bind:checked={pageState.form.izinRekaman}
            />
            {pageState.form.izinRekaman ? 'Nyala' : 'Mati'}
          </label>
        </div>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="text-[13px] text-murot-ink">Catat transaksi</span>
          <label class="inline-flex min-h-[32px] cursor-pointer items-center gap-1.5 text-[12px]">
            <input
              type="checkbox"
              aria-label="Catat transaksi"
              bind:checked={pageState.form.catatTransaksi}
            />
            {pageState.form.catatTransaksi ? 'Nyala' : 'Mati'}
          </label>
        </div>
        <span class="text-[13px] text-murot-muted">Butuh izin media foto atau dokumen.</span>
        <button type="button" class="murot-btn murot-btn-primary" onclick={savePrivacySettings}>
          Simpan privasi
        </button>
      </div>

      <div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
        <b class="font-bold">Deteksi spam &amp; ancaman</b>
        <div class="flex flex-wrap items-center justify-start gap-2">
          {#each pageState.blueprint.sensitivityLevels as lvl (lvl)}
            <button
              type="button"
              class="murot-btn {pageState.form.sensitivity === lvl
                ? 'murot-btn-primary'
                : 'murot-btn-secondary'}"
              onclick={() => pageState.setSensitivity(lvl)}
            >
              {lvl}
            </button>
          {/each}
        </div>
      </div>
    </div>

    <!-- Column 2 -->
    <div class="flex min-w-0 flex-col gap-2.5">
      <div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
        <b class="font-bold">Bobot kepentingan chat</b>
        <span class="text-[13px] text-murot-muted">
          Isi 1–10 per jenis obrolan. Dipakai untuk mengurutkan chat di dashboard.
        </span>
        {#each ['OBROLAN_CURHAT', 'OBROLAN_BIASA', 'OBROLAN_PEKERJAAN', 'OBROLAN_PRODUCTIVE', 'OBROLAN_TRANSAKSIONAL', 'OBROLAN_ANCAMAN', 'OBROLAN_SPAM'] as chatType (chatType)}
          <div class="flex flex-nowrap items-center justify-between gap-2">
            <span class="text-[13px] text-murot-ink">{chatType}</span>
            <input
              type="number"
              min="1"
              max="10"
              aria-label="Bobot {chatType}"
              bind:value={
                () => GetKeBobotKepentinganChat(chatType),
                (v) => BindKeBobotKepentinganChat(chatType, v)
              }
              class="box-border min-h-[44px] w-16 rounded-[10px] border border-murot-border px-2 font-sans text-[13px]"
            />
          </div>
        {/each}
        <div class="flex items-center justify-between gap-2">
          <b class="font-bold">Total</b>
          <b class="font-bold">{pageState.chatTotal} / 70</b>
        </div>
        <button type="button" class="murot-btn murot-btn-primary" onclick={saveChatWeights}>
          Simpan
        </button>
      </div>

      <div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
        <b class="font-bold">Bobot kepentingan relasi</b>
        <span class="text-[13px] text-murot-muted">
          Isi 1–10 per jenis relasi. Dipakai untuk menentukan seberapa penting chat dari tiap relasi
          di dashboard.
        </span>
        {#each ['FRIEND', 'FAMILY', 'PARTNER', 'WORK_PARTNER', 'PRODUCTIVE', 'TRANSACTIONAL', 'UNKNOWN'] as relation (relation)}
          <div class="flex flex-nowrap items-center justify-between gap-2">
            <span class="text-[13px] text-murot-ink">{relation}</span>
            <input
              type="number"
              min="1"
              max="10"
              aria-label="Bobot {relation}"
              bind:value={
                () => GetKeBobotKepentinganRelation(relation),
                (v) => BindKeBobotKepentinganRelation(relation, v)
              }
              class="box-border min-h-[44px] w-16 rounded-[10px] border border-murot-border px-2 font-sans text-[13px]"
            />
          </div>
        {/each}
        <div class="flex items-center justify-between gap-2">
          <b class="font-bold">Total</b>
          <b class="font-bold">{pageState.relationTotal} / 70</b>
        </div>
        <button type="button" class="murot-btn murot-btn-primary" onclick={saveRelationWeights}>
          Simpan
        </button>
      </div>
    </div>

    <!-- Column 3 -->
    <div class="flex min-w-0 flex-col gap-2.5">
      <div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
        <b class="font-bold">Kredensial</b>
        <span class="text-[13px] text-murot-muted">
          Password dan API key dikelola di halaman terpisah.
        </span>
        <a href="/kredensial" class="murot-btn murot-btn-secondary">Kelola kredensial ›</a>
      </div>

      <div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
        <b class="font-bold">Sesi WhatsApp</b>
        <span
          class="text-[13px] {BotWhatsappState.isPaired() || UsersDataState.bs?.status === 'PAIRED'
            ? 'text-murot-primary'
            : 'text-murot-warn'}"
        >
          {BotWhatsappState.isPaired() || UsersDataState.bs?.status === 'PAIRED'
            ? 'Tersambung sejak 17 Des 08.00'
            : 'Belum tersambung (Unpaired)'}
        </span>
        <button type="button" class="murot-btn murot-btn-secondary" onclick={disconnectPairing}>
          Putuskan pairing
        </button>
        <button
          type="button"
          class="murot-btn murot-btn-secondary"
          onclick={() => (window.location.href = '/pairing')}
        >
          Pairing ulang
        </button>
        <button
          type="button"
          class="murot-btn murot-btn-secondary"
          onclick={async () => {
            await logoutAccount();
            await goto('/');
          }}
        >
          Keluar akun
        </button>
        <button type="button" class="murot-btn murot-btn-primary" onclick={saveSettings}>
          Simpan pengaturan
        </button>
      </div>

      <div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
        <b class="font-bold">Pengecualian Privasi Relasi</b>
        <span class="text-[12px] text-murot-muted">
          Relasi yang dicentang dikecualikan dari pengawasan AI.
        </span>
        <div class="flex flex-col gap-1.5">
          {#each pageState.form.relationExclusion as item (item.relation)}
            <label
              class="flex cursor-pointer items-center gap-2 rounded-lg border border-murot-border bg-white px-3 py-2 text-[13px] text-murot-ink hover:bg-murot-surface-muted"
            >
              <input
                type="checkbox"
                class="h-4 w-4 cursor-pointer accent-blue-600"
                bind:checked={item.exclusion}
              />
              {item.relation}
            </label>
          {/each}
        </div>
        <button
          type="button"
          class="murot-btn murot-btn-primary"
          onclick={savePrivacyRelationsExclusions}
        >
          Simpan privasi
        </button>
      </div>
    </div>
  </div>
</div>
