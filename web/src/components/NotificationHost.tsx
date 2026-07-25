import { useNotifications } from '../hooks/useNotifications';
import { Trophy, Target, Bell, X } from 'lucide-react';
import './NotificationHost.css';

export default function NotificationHost() {
  const { toasts, dismiss } = useNotifications();

  if (toasts.length === 0) return null;

  return (
    <div className="toast-host">
      {toasts.map(t => (
        <div key={t.id} className={`toast toast-${t.kind}`}>
          <div className="toast-icon">
            {t.kind === 'elo' ? <Trophy size={18} />
              : t.kind === 'match' ? <Target size={18} />
              : <Bell size={18} />}
          </div>
          <div className="toast-content">
            <div className="toast-title">{t.title}</div>
            {t.body && <div className="toast-body">{t.body}</div>}
          </div>
          <button className="toast-close" onClick={() => dismiss(t.id)} aria-label="Dismiss">
            <X size={14} />
          </button>
        </div>
      ))}
    </div>
  );
}
