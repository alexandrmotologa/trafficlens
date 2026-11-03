import { useEffect } from 'react';
import { SessionSummary } from '../types';

interface KeyboardShortcutsOptions {
  sessions: SessionSummary[];
  selectedSessionId: string | null;
  setSelectedSessionId: (id: string | null) => void;
  isPaused: boolean;
  setIsPaused: (val: boolean) => void;
  onClear: () => void;
  onCloseModals: () => void;
}

export function useKeyboardShortcuts({
  sessions,
  selectedSessionId,
  setSelectedSessionId,
  isPaused,
  setIsPaused,
  onClear,
  onCloseModals,
}: KeyboardShortcutsOptions) {
  useEffect(() => {
    function handleKeyDown(e: KeyboardEvent) {
      const activeEl = document.activeElement;
      const isInput =
        activeEl instanceof HTMLInputElement || activeEl instanceof HTMLTextAreaElement;

      // Ctrl+K / Cmd+K -> Focus Search
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        const searchInput = document.getElementById('searchInput');
        searchInput?.focus();
        return;
      }

      // Escape -> Close modal or drawer
      if (e.key === 'Escape') {
        onCloseModals();
        setSelectedSessionId(null);
        return;
      }

      // If user is currently typing in an input/textarea, do not trigger single-key hotkeys
      if (isInput) return;

      // Space -> Toggle Pause/Resume
      if (e.code === 'Space') {
        e.preventDefault();
        setIsPaused(!isPaused);
        return;
      }

      // Backspace / Delete -> Clear buffer
      if (e.key === 'Backspace' || e.key === 'Delete') {
        e.preventDefault();
        if (confirm('Clear all captured traffic sessions?')) {
          onClear();
        }
        return;
      }

      // ArrowUp / ArrowDown -> Cycle session selection
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
        e.preventDefault();
        if (sessions.length === 0) return;

        const currentIndex = sessions.findIndex((s) => s.id === selectedSessionId);
        if (e.key === 'ArrowDown') {
          const nextIndex = currentIndex < sessions.length - 1 ? currentIndex + 1 : 0;
          setSelectedSessionId(sessions[nextIndex].id);
        } else {
          const prevIndex = currentIndex > 0 ? currentIndex - 1 : sessions.length - 1;
          setSelectedSessionId(sessions[prevIndex].id);
        }
      }
    }

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [sessions, selectedSessionId, setSelectedSessionId, isPaused, setIsPaused, onClear, onCloseModals]);
}
