import { useState, type FormEvent } from 'react';
import { Link, useOutletContext } from 'react-router';
import { Icon } from '../../app/Icons';
import { pagesPreview } from '../../app/runtime';

export type Profile = { name: string; email: string };
export type ProfileContext = { profile: Profile; setProfile: (profile: Profile) => void };

export function ProfilePage() {
  const { profile, setProfile } = useOutletContext<ProfileContext>();
  const [editing, setEditing] = useState(false);
  const [status, setStatus] = useState('');

  function saveProfile(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const fields = new FormData(form);
    const name = String(fields.get('name')).trim();
    if (!name) {
      const input = form.elements.namedItem('name') as HTMLInputElement;
      input.setCustomValidity('Enter your full name.');
      input.reportValidity();
      return;
    }
    setProfile({ name, email: String(fields.get('email')).trim() });
    setEditing(false);
    setStatus('Sample profile updated for this visit.');
  }

  return <section className="settings-page">
    <h1 tabIndex={-1}>Profile</h1>
    <section className="area-state profile-card">
      <span className="profile-avatar">{pagesPreview
        ? profile.name.split(/\s+/).slice(0, 2).map(word => Array.from(word)[0] ?? '').join('').toUpperCase()
        : <Icon name="user" />}</span>
      <div><h2>{profile.name}</h2>
        {profile.email && <p>{profile.email}</p>}
        <small>{pagesPreview ? 'Sample profile' : 'Signed in'}</small>
      </div>
      {pagesPreview && <button type="button" className="secondary" aria-expanded={editing}
        onClick={() => { setEditing(!editing); setStatus(''); }}>Edit</button>}
    </section>
    {editing && <form className="area-state preference-panel" onSubmit={saveProfile}>
      <p>Use sample information. These fields reset when you reload.</p>
      <label htmlFor="profile-name">Full name</label>
      <input id="profile-name" name="name" maxLength={80} defaultValue={profile.name} required
        onInput={event => event.currentTarget.setCustomValidity('')} />
      <label htmlFor="profile-email">Email address</label>
      <input id="profile-email" name="email" type="email" maxLength={254} defaultValue={profile.email} required />
      <div className="input-actions">
        <button type="submit">Save</button>
        <button type="button" className="secondary" onClick={() => setEditing(false)}>Cancel</button>
      </div>
    </form>}
    <p role="status">{status}</p>
    <nav className="profile-links" aria-label="Profile settings">
      <Link to="/profile/password">Change password</Link>
      <Link to="/languages">Languages</Link>
      <Link to="/settings">Appearance</Link>
    </nav>
  </section>;
}

export function PasswordPage() {
  const [status, setStatus] = useState('');
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const password = form.elements.namedItem('new') as HTMLInputElement;
    const confirm = form.elements.namedItem('confirm') as HTMLInputElement;
    if (password.value !== confirm.value) {
      confirm.setCustomValidity('The new passwords do not match.');
      confirm.reportValidity();
      return;
    }
    form.reset();
    setStatus('Preview complete. No account credentials were updated.');
  }

  return <section className="settings-page">
    <h1 tabIndex={-1}>Change password</h1>
    {pagesPreview ? <form className="area-state preference-panel" onSubmit={submit}
      onInput={event => {
        (event.currentTarget.elements.namedItem('confirm') as HTMLInputElement).setCustomValidity('');
        setStatus('');
      }}>
      <p>Use sample passwords to try this flow.</p>
      <label htmlFor="profile-current-password">Current password</label>
      <input id="profile-current-password" name="current" type="password" autoComplete="off" required />
      <label htmlFor="profile-new-password">New password</label>
      <input id="profile-new-password" name="new" type="password" autoComplete="off" required />
      <label htmlFor="profile-confirm-password">Confirm new password</label>
      <input id="profile-confirm-password" name="confirm" type="password" autoComplete="off" required />
      <div className="input-actions"><button type="submit">Save password</button><Link to="/profile">Cancel</Link></div>
      <p role="status">{status}</p>
    </form> : <p className="area-state">Password changes are managed by the PVO operator.</p>}
    <Link to="/profile">Back to profile</Link>
  </section>;
}
