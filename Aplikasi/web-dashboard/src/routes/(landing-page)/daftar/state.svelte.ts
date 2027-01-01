import { goto } from '$app/navigation';
import { UsersDataState } from '#lib/state/global.svelte.ts';
import { DaftarBlueprint, type DaftarFormState } from './blueprint';

export class DaftarPageState {
  blueprint = new DaftarBlueprint();
  form = $state<DaftarFormState>({
    nama: '',
    email: '',
    nomorWhatsApp: '',
    kataSandi: '',
  });
  message = $state('');

  setField<K extends keyof DaftarFormState>(key: K, value: string) {
    this.blueprint.setField(this.form, key, value);
  }

  async submitDaftar(event: MouseEvent) {
    event.preventDefault();
    const nextEmail = this.form.email.trim();
    const nextPhone = this.form.nomorWhatsApp.trim();
    if (!nextEmail || !this.form.kataSandi) {
      this.message = 'Email dan kata sandi wajib diisi.';
      return;
    }

    try {
      const status = await UsersDataState.AuthRegis(
        nextEmail,
        this.form.kataSandi,
        this.form.nama.trim() || undefined,
        nextPhone || undefined,
      );
      if (status === 200 || status === 201) {
        this.message = '';
        await goto('/masuk');
        return;
      }
      this.message = `Gagal mendaftar (status ${status}).`;
    } catch (error) {
      this.message = error instanceof Error ? error.message : 'Tidak dapat menghubungi server.';
    }
  }
}
