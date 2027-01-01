import { goto } from '$app/navigation';
import { UsersDataState } from '#lib/state/global.svelte.ts';
import { MasukBlueprint, type MasukFormState } from './blueprint';

export class MasukPageState {
  blueprint = new MasukBlueprint();
  form = $state<MasukFormState>({
    email: '',
    kataSandi: '',
  });
  message = $state('');

  setField<K extends keyof MasukFormState>(key: K, value: string) {
    this.blueprint.setField(this.form, key, value);
  }

  async submitMasuk(event: MouseEvent) {
    event.preventDefault();
    const nextEmail = this.form.email.trim();
    if (!nextEmail || !this.form.kataSandi) {
      this.message = 'Email dan kata sandi wajib diisi.';
      return;
    }

    try {
      const status = await UsersDataState.AuthLogin(nextEmail, this.form.kataSandi);
      if (status === 200 && UsersDataState.u?.id) {
        this.message = '';
        await goto('/pairing');
        return;
      }
      this.message =
        status === 400 || status === 401 || status === 404
          ? 'Email atau kata sandi tidak sesuai.'
          : `Gagal masuk (status ${status}).`;
    } catch (error) {
      this.message = error instanceof Error ? error.message : 'Tidak dapat menghubungi server.';
    }
  }
}
