import { KredensialBlueprint, type KredensialFormState } from './blueprint';

export class KredensialPageState {
  blueprint = new KredensialBlueprint();
  form = $state<KredensialFormState>({
    currentPassword: '',
    newPassword: '',
    confirmPassword: '',
    tier: 'FREE',
    newApiKey: '',
  });
  message = $state('');

  setTier(tier: KredensialFormState['tier']) {
    this.form.tier = tier;
  }

  changePassword() {
    const err = this.blueprint.validatePasswordChange(this.form);
    if (err) return;
    this.form.currentPassword = '';
    this.form.newPassword = '';
    this.form.confirmPassword = '';
  }
}
