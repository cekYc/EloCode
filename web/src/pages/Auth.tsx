import { useState, type ReactNode } from 'react';
import { Link, Navigate, useLocation } from 'react-router-dom';
import { ErrorNotice, PageHeader } from '../components/States';
import { useAuth } from '../hooks/useAuth';
import { api, errorMessage } from '../lib/api';

export function SignIn() {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  return (
    <AuthForm title="Sign in" submit={() => api.login({ email, password })} other={{ to: '/register', text: 'New here?', action: 'Create an account' }}>
      <EmailField value={email} onChange={setEmail} />
      <label className="field">
        <span>Password</span>
        <input className="input" type="password" autoComplete="current-password" required value={password} onChange={(e) => setPassword(e.target.value)} />
      </label>
    </AuthForm>
  );
}

export function SignUp() {
  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  return (
    <AuthForm title="Create account" submit={() => api.register({ username, email, password })} other={{ to: '/login', text: 'Already have an account?', action: 'Sign in' }}>
      <label className="field">
        <span>Username</span>
        <input className="input" autoComplete="username" required minLength={2} maxLength={32} value={username} onChange={(e) => setUsername(e.target.value)} />
      </label>
      <EmailField value={email} onChange={setEmail} />
      <label className="field">
        <span>Password</span>
        <input className="input" type="password" autoComplete="new-password" required minLength={6} value={password} onChange={(e) => setPassword(e.target.value)} />
        <span className="muted small">At least 6 characters</span>
      </label>
    </AuthForm>
  );
}

function EmailField({ value, onChange }: { value: string; onChange: (value: string) => void }) {
  return (
    <label className="field">
      <span>Email</span>
      <input className="input" type="email" autoComplete="email" required value={value} onChange={(e) => onChange(e.target.value)} />
    </label>
  );
}

interface AuthFormProps {
  title: string;
  submit: () => ReturnType<typeof api.login>;
  other: { to: string; text: string; action: string };
  children: ReactNode;
}

function AuthForm({ title, submit, other, children }: AuthFormProps) {
  const { user, signIn } = useAuth();
  const { state } = useLocation();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  // Signing in, or already being signed in, leads back to where the visitor was.
  if (user) return <Navigate to={(state as { from?: string } | null)?.from ?? '/arena'} replace />;

  const handle = async (event: React.FormEvent) => {
    event.preventDefault();
    setBusy(true);
    setError('');
    try {
      signIn(await submit());
    } catch (e) {
      setError(errorMessage(e));
      setBusy(false);
    }
  };

  return (
    <div className="container narrow">
      <PageHeader title={title} />
      <form className="stack" onSubmit={(e) => void handle(e)}>
        {children}
        <ErrorNotice message={error} />
        <button className="button primary wide" disabled={busy}>{busy ? 'One moment…' : title}</button>
      </form>
      <p style={{ marginTop: 24 }}>{other.text} <Link to={other.to} state={state}>{other.action}</Link></p>
    </div>
  );
}
