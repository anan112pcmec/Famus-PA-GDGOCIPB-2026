<script lang="ts">
  import type { PageProps } from './$types';
  import { KredensialPageState } from './state.svelte';
  import { UsersDataState } from '#lib/state/global.svelte.ts';
  import { Helper } from '#lib/helper/helper.sever.ts';
  import { ConfigCache } from '#lib/cache/config.ts';
  import { ModelsEnums } from '#lib/models/enums.ts';

  let { data }: PageProps = $props();
  const pageState = new KredensialPageState();
  if (UsersDataState.uac?.tier && ModelsEnums.tierKeyCheck(UsersDataState.uac.tier)) {
    pageState.form.tier = UsersDataState.uac.tier;
  }
  const maskedKey = $derived(
    typeof UsersDataState.uac?.gemini_api_key_enc === 'string' &&
      UsersDataState.uac.gemini_api_key_enc.length > 0
      ? pageState.blueprint.maskKey(UsersDataState.uac.gemini_api_key_enc)
      : null,
  );
  const updatedLabel = $derived(
    UsersDataState.uac?.updated_at
      ? (UsersDataState.uac.updated_at instanceof Date
          ? UsersDataState.uac.updated_at
          : new Date(UsersDataState.uac.updated_at)
        ).toLocaleDateString('id-ID')
      : '',
  );

  async function changePassword() {
    const err = pageState.blueprint.validatePasswordChange(pageState.form);
    if (err) {
      pageState.message = err;
      return;
    }
    const passwordHash = await Helper.HashPasswordDeterministic(
      pageState.form.newPassword,
      ConfigCache.ServerHashKey,
    );
    const status = await UsersDataState.UpdateUsers({
      id: UsersDataState.u?.id,
      password_hash: passwordHash,
    });
    if (status === 200) {
      pageState.message = 'Password berhasil diperbarui.';
      pageState.changePassword();
    } else {
      pageState.message = `Gagal memperbarui password (${status}).`;
    }
  }

  async function saveApiKey() {
    if (!UsersDataState.uac) {
      pageState.message =
        'Record kredensial belum tersedia. Lengkapi modal onboarding terlebih dahulu.';
      return;
    }
    const raw = pageState.form.newApiKey.trim();
    const status = await UsersDataState.UpdateUserAICredential({
      user_id: UsersDataState.u?.id,
      tier: pageState.form.tier,
      ...(raw ? { gemini_api_key_enc: btoa(raw) } : {}),
    });
    if (status === 200) {
      pageState.form.newApiKey = '';
      pageState.message = 'Kredensial AI berhasil diperbarui.';
    } else {
      pageState.message = `Gagal menyimpan API key (${status}).`;
    }
  }

  async function deleteApiKey() {
    if (!UsersDataState.uac) {
      pageState.message = 'Record kredensial belum tersedia.';
      return;
    }
    const status = await UsersDataState.UpdateUserAICredential({
      user_id: UsersDataState.u?.id,
      gemini_api_key_enc: btoa(''),
    });
    pageState.message =
      status === 200 ? 'API key berhasil dihapus.' : `Gagal menghapus API key (${status}).`;
  }
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<div class="flex min-w-0 flex-1 flex-col gap-3.5 p-6">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <div class="flex min-w-0 flex-col gap-0">
      <a
        href="/pengaturan"
        class="inline-flex min-h-[44px] items-center text-[13px] font-semibold no-underline"
      >
        ‹ Pengaturan
      </a>
      <h1 class="m-0 text-[24px] font-bold">Kredensial</h1>
    </div>
    <span class="text-[13px] text-murot-muted">
      ● Kredensial AI {UsersDataState.uac ? 'tersedia' : 'belum tersedia'}
    </span>
  </div>

  <span class="text-[13px] text-murot-muted">Kelola password dan API key akun kamu.</span>

  <div class="grid grid-cols-2 items-start gap-3.5">
    <div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
      <b class="font-bold">Ubah password</b>
      <span class="text-[13px] text-murot-muted">
        Gunakan password yang belum pernah kamu pakai di tempat lain.
      </span>
      <div class="flex flex-col gap-1">
        <span class="text-[13px] font-semibold">Password saat ini</span>
        <input
          type="password"
          aria-label="Password saat ini"
          placeholder="Password saat ini"
          autocomplete="off"
          class="murot-input"
          bind:value={pageState.form.currentPassword}
        />
      </div>
      <div class="flex flex-col gap-1">
        <span class="text-[13px] font-semibold">Password baru</span>
        <input
          type="password"
          aria-label="Password baru"
          placeholder="Minimal 8 karakter"
          autocomplete="off"
          class="murot-input"
          bind:value={pageState.form.newPassword}
        />
      </div>
      <div class="flex flex-col gap-1">
        <span class="text-[13px] font-semibold">Konfirmasi password baru</span>
        <input
          type="password"
          aria-label="Konfirmasi password baru"
          placeholder="Ulangi password baru"
          autocomplete="off"
          class="murot-input"
          bind:value={pageState.form.confirmPassword}
        />
      </div>
      <span class="text-[12px] text-murot-muted">
        Setelah diubah, sesi di perangkat lain akan keluar.
      </span>
      <button type="button" class="murot-btn murot-btn-primary" onclick={changePassword}>
        Ubah password
      </button>
    </div>

    <div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
      <b class="font-bold">API key AI</b>
      <span class="text-[13px] text-murot-muted">
        Atur tier kredensial dan simpan API key Gemini.
      </span>
      <label class="flex flex-col gap-1 text-[13px] font-semibold">
        Tier
        <select
          class="murot-input"
          value={pageState.form.tier}
          onchange={(event) => {
            const tier = event.currentTarget.value;
            if (ModelsEnums.tierKeyCheck(tier)) pageState.setTier(tier);
          }}
        >
          <option value="FREE">Free</option>
          <option value="ONE">Tier 1</option>
          <option value="TWO">Tier 2</option>
          <option value="THREE">Tier 3</option>
        </select>
      </label>

      <div
        class="flex flex-col gap-0.5 rounded-[10px] border border-murot-border bg-murot-bg p-2.5"
      >
        <span class="text-[13px] font-semibold">Gemini API key tersimpan</span>
        {#if maskedKey}
          <span class="text-[13px] tracking-[0.02em]">{maskedKey}</span>
          <span class="text-[12px] text-murot-muted">Tersimpan · {updatedLabel}</span>
        {:else}
          <span class="text-[13px] text-murot-muted">Belum ada API key tersimpan</span>
        {/if}
      </div>
      {#if pageState.message}
        <p role="status" class="m-0 text-[13px] text-murot-muted">{pageState.message}</p>
      {/if}

      <div class="flex flex-col gap-1">
        <span class="text-[13px] font-semibold">Ganti API key Gemini</span>
        <input
          type="password"
          aria-label="Ganti API key Gemini"
          placeholder="Tempel API key baru"
          autocomplete="off"
          class="murot-input"
          bind:value={pageState.form.newApiKey}
        />
      </div>
      <span class="text-[12px] text-murot-muted">
        API key tidak pernah ditampilkan penuh dan diproses terenkripsi oleh backend.
      </span>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <button type="button" class="murot-btn murot-btn-primary" onclick={saveApiKey}>
          Simpan API key
        </button>
        <button
          type="button"
          class="murot-btn murot-btn-secondary text-murot-danger hover:text-murot-danger"
          onclick={deleteApiKey}
        >
          Hapus API key
        </button>
      </div>
    </div>
  </div>
</div>
