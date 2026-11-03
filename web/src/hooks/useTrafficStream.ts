import { useState, useEffect, useRef, useCallback } from 'react';
import { SessionSummary, ServerStatus, PendingBreakpoint } from '../types';

export function useTrafficStream() {
  const [sessions, setSessions] = useState<SessionSummary[]>([]);
  const [connected, setConnected] = useState<boolean>(false);
  const [isPaused, setIsPaused] = useState<boolean>(false);
  const [status, setStatus] = useState<ServerStatus | null>(null);
  const [pendingBreakpoints, setPendingBreakpoints] = useState<PendingBreakpoint[]>([]);
  const [systemProxyEnabled, setSystemProxyEnabled] = useState<boolean>(false);
  const [throttlePreset, setThrottlePreset] = useState<string>('none');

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

  const fetchSystemProxyStatus = useCallback(async () => {
    try {
      const res = await fetch('/api/v1/system-proxy/status');
      if (res.ok) {
        const data = await res.json();
        setSystemProxyEnabled(data.enabled);
      }
    } catch {
      // Ignore
    }
  }, []);

  const fetchBreakpoints = useCallback(async () => {
    try {
      const res = await fetch('/api/v1/breakpoints');
      if (res.ok) {
        const data = await res.json();
        setPendingBreakpoints(data);
      }
    } catch {
      // Ignore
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
    fetchSystemProxyStatus();
    fetchBreakpoints();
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
        try {
          const msg = JSON.parse(event.data);

          if (msg.type === 'breakpoint_paused') {
            setPendingBreakpoints((prev) => [msg.data, ...prev]);
            return;
          }

          if (msg.type === 'breakpoint_resumed') {
            setPendingBreakpoints((prev) => prev.filter((b) => b.id !== msg.data.id));
            return;
          }

          if (isPausedRef.current) return;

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

    const statusInterval = setInterval(() => {
      fetchStatus();
      fetchSystemProxyStatus();
    }, 5000);

    return () => {
      clearInterval(statusInterval);
      clearTimeout(reconnectTimer);
      ws?.close();
    };
  }, [fetchStatus, fetchSystemProxyStatus, fetchBreakpoints, fetchSessions]);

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

  const toggleSystemProxy = async () => {
    try {
      const nextState = !systemProxyEnabled;
      const res = await fetch('/api/v1/system-proxy/toggle', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ enable: nextState }),
      });
      if (res.ok) {
        const data = await res.json();
        setSystemProxyEnabled(data.enabled);
      }
    } catch (err) {
      console.error('Failed to toggle system proxy', err);
    }
  };

  const changeThrottle = async (preset: string) => {
    setThrottlePreset(preset);
    let delayMs = 0;
    let rateLimitKbps = 0;

    switch (preset) {
      case 'slow3g':
        delayMs = 400;
        rateLimitKbps = 50;
        break;
      case 'fast3g':
        delayMs = 150;
        rateLimitKbps = 200;
        break;
      case '4g':
        delayMs = 50;
        rateLimitKbps = 1250;
        break;
      case 'offline':
        delayMs = 10000;
        rateLimitKbps = 0;
        break;
    }

    try {
      await fetch('/api/v1/throttle', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ delayMs, rateLimitKbps }),
      });
    } catch (err) {
      console.error('Failed to set throttle', err);
    }
  };

  const resumeBreakpoint = async (id: string, body: string, headers: Record<string, string>) => {
    try {
      await fetch(`/api/v1/breakpoints/${id}/resume`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ action: 'resume', overrideBody: body, headers }),
      });
      setPendingBreakpoints((prev) => prev.filter((b) => b.id !== id));
    } catch (err) {
      console.error('Failed to resume breakpoint', err);
    }
  };

  const dropBreakpoint = async (id: string) => {
    try {
      await fetch(`/api/v1/breakpoints/${id}/resume`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ action: 'drop' }),
      });
      setPendingBreakpoints((prev) => prev.filter((b) => b.id !== id));
    } catch (err) {
      console.error('Failed to drop breakpoint', err);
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
    pendingBreakpoints,
    systemProxyEnabled,
    toggleSystemProxy,
    throttlePreset,
    changeThrottle,
    resumeBreakpoint,
    dropBreakpoint,
  };
}
