import { useState, useEffect, useRef, useCallback } from 'react';
import { SessionSummary, ServerStatus } from '../types';

export function useTrafficStream() {
  const [sessions, setSessions] = useState<SessionSummary[]>([]);
  const [connected, setConnected] = useState<boolean>(false);
  const [isPaused, setIsPaused] = useState<boolean>(false);
  const [status, setStatus] = useState<ServerStatus | null>(null);

  const isPausedRef = useRef(isPaused);
  isPausedRef.current = isPaused;

  const fetchStatus = useCallback(async () => {
    try {
      const res = await fetch('/api/v1/status');
      if (res.ok) {
        const data = await res.json();
        setStatus(data);
      }
    } catch {
      // Ignore initial load failure
    }
  }, []);

  const fetchSessions = useCallback(async () => {
    try {
      const res = await fetch('/api/v1/sessions?limit=200');
      if (res.ok) {
        const data = await res.json();
        setSessions(data.items || []);
      }
    } catch {
      // Ignore
    }
  }, []);

  useEffect(() => {
    fetchStatus();
    fetchSessions();

    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${protocol}//${window.location.host}/api/v1/ws`;

    let ws: WebSocket | null = null;
    let reconnectTimer: any = null;

    function connect() {
      ws = new WebSocket(wsUrl);

      ws.onopen = () => {
        setConnected(true);
      };

      ws.onmessage = (event) => {
        if (isPausedRef.current) return;

        try {
          const msg = JSON.parse(event.data);
          if (msg.type === 'session_created') {
            setSessions((prev) => [msg.data, ...prev].slice(0, 5000));
          } else if (msg.type === 'session_updated') {
            setSessions((prev) =>
              prev.map((s) => (s.id === msg.data.id ? msg.data : s))
            );
          }
        } catch {
          // Ignore parse errors
        }
      };

      ws.onclose = () => {
        setConnected(false);
        reconnectTimer = setTimeout(connect, 2000);
      };

      ws.onerror = () => {
        ws?.close();
      };
    }

    connect();

    const statusInterval = setInterval(fetchStatus, 5000);

    return () => {
      clearInterval(statusInterval);
      clearTimeout(reconnectTimer);
      ws?.close();
    };
  }, [fetchStatus, fetchSessions]);

  const clearSessions = async () => {
    try {
      await fetch('/api/v1/sessions', { method: 'DELETE' });
      setSessions([]);
    } catch (err) {
      console.error('Failed to clear sessions', err);
    }
  };

  const toggleBookmark = async (id: string) => {
    try {
      const res = await fetch(`/api/v1/sessions/${id}/bookmark`, { method: 'POST' });
      if (res.ok) {
        const data = await res.json();
        setSessions((prev) =>
          prev.map((s) => (s.id === id ? { ...s, bookmarked: data.bookmarked } : s))
        );
      }
    } catch (err) {
      console.error('Failed to toggle bookmark', err);
    }
  };

  return {
    sessions,
    connected,
    isPaused,
    setIsPaused,
    status,
    clearSessions,
    toggleBookmark,
    refetchStatus: fetchStatus,
  };
}
