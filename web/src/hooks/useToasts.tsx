import { createContext, useCallback, useContext, useState, type ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { X } from 'lucide-react';

interface Toast {
  title: string;
  body?: string;
  link?: string;
  kind?: 'info' | 'success' | 'error';
}

const ToastContext = createContext<(toast: Toast) => void>(() => {});

const SHOWN_FOR = 8000;

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<(Toast & { id: string })[]>([]);

  const dismiss = useCallback((id: string) => setToasts((all) => all.filter((t) => t.id !== id)), []);
  const show = useCallback((toast: Toast) => {
    const id = crypto.randomUUID();
    setToasts((all) => [...all, { ...toast, id }]);
    window.setTimeout(() => dismiss(id), SHOWN_FOR);
  }, [dismiss]);

  return (
    <ToastContext value={show}>
      {children}
      <div className="toasts" role="status">
        {toasts.map(({ id, title, body, link, kind = 'info' }) => (
          <div key={id} className={`toast toast-${kind}`}>
            <div>
              <strong>{link ? <Link to={link} onClick={() => dismiss(id)}>{title}</Link> : title}</strong>
              {body && <p>{body}</p>}
            </div>
            <button className="icon-button" onClick={() => dismiss(id)} aria-label="Dismiss"><X size={16} /></button>
          </div>
        ))}
      </div>
    </ToastContext>
  );
}

export const useToast = () => useContext(ToastContext);
