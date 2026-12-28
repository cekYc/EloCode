import { useEffect, useState } from 'react';
import { useAuth } from '../hooks/useAuth';
import { useLive, useLiveEvent } from '../hooks/useLive';
import { plural } from '../lib/format';
import type { ExecutionResult, RoomPresence } from '../lib/types';
import { Avatar } from './Badges';
import { RunButton, RunOutput, useRunner } from './RunCode';

interface LiveRoomProps {
  questionId: string;
  language: string;
  /** The masked code. The original must never be shared here. */
  initialCode: string;
  canRun: boolean;
}

/** An editor whose contents and results everyone in the room sees. */
export default function LiveRoom({ questionId, language, initialCode, canRun }: LiveRoomProps) {
  const { user } = useAuth();
  const { connected, send } = useLive();
  const [code, setCode] = useState(initialCode);
  const [presence, setPresence] = useState<RoomPresence>({ users: [], spectators: 0 });
  const [lastEditor, setLastEditor] = useState('');

  const share = (result: ExecutionResult) => send({ type: 'sandbox_run', roomId: questionId, payload: { result } });
  const runner = useRunner(language, canRun, share);

  // Joins again after a lost connection. The server then sends the current code.
  useEffect(() => {
    if (!connected) return;
    send({ type: 'room_join', roomId: questionId });
    return () => send({ type: 'room_leave', roomId: questionId });
  }, [connected, send, questionId]);

  useLiveEvent('room_presence', setPresence);
  useLiveEvent('sandbox_run', ({ result }) => runner.setResult(result));
  useLiveEvent('code_edit', (edit) => {
    setCode(edit.code);
    setLastEditor(edit.author);
  });

  const edit = (value: string) => {
    setCode(value);
    setLastEditor('');
    send({ type: 'code_edit', roomId: questionId, payload: { code: value } });
  };

  return (
    <>
      <section className="panel" aria-label="Shared editor">
        <div className="panel-header">
          <h2>Shared editor</h2>
          {connected
            ? presence.users.map((u) => <span key={u.userId} title={u.username}><Avatar name={u.username} size={26} /></span>)
            : <span className="badge warning">Reconnecting…</span>}
          {presence.spectators > 0 && <span className="muted small">{plural(presence.spectators, 'guest')} watching</span>}
          <span className="muted small">{lastEditor && `Last edited by ${lastEditor}`}</span>
          <span className="push"><RunButton runner={runner} code={code} /></span>
        </div>
        <textarea className="input code-input" value={code} onChange={(e) => edit(e.target.value)} readOnly={!user || !connected}
          spellCheck={false} aria-label="Shared code" title={user ? undefined : 'Sign in to edit'} />
      </section>
      <RunOutput runner={runner} />
    </>
  );
}
