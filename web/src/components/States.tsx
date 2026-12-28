import type { ReactNode } from 'react';
import { CircleAlert } from 'lucide-react';

export function Loading() {
  return <div className="loading" role="status">Loading…</div>;
}

export function ErrorNotice({ message, retry }: { message: string; retry?: () => void }) {
  if (!message) return null;
  return (
    <div className="notice error" role="alert">
      <CircleAlert size={18} aria-hidden />
      <span>{message}</span>
      {retry && <button className="button compact push" onClick={retry}>Try again</button>}
    </div>
  );
}

export function Empty({ title, children }: { title: string; children?: ReactNode }) {
  return <div className="empty"><h2>{title}</h2>{children}</div>;
}

export function PageHeader({ title, intro, children }: { title: string; intro?: string; children?: ReactNode }) {
  return (
    <header className="page-header">
      <div>
        <h1>{title}</h1>
        {intro && <p>{intro}</p>}
      </div>
      {children}
    </header>
  );
}
