import React, { useState, useMemo } from 'react';
import { Navbar } from './components/Navbar';
import { PacketStreamTable } from './components/PacketStreamTable';
import { RequestDetailView } from './components/RequestDetailView';
import { DiffModal } from './components/DiffModal';
import { RuleEditorModal } from './components/RuleEditorModal';
import { CAInstallerModal } from './components/CAInstallerModal';
import { ExportModal } from './components/ExportModal';
import { BreakpointModal } from './components/BreakpointModal';
import { useTrafficStream } from './hooks/useTrafficStream';
import { useKeyboardShortcuts } from './hooks/useKeyboardShortcuts';
import { Session, SessionSummary } from './types';

export function App() {
  const {
    sessions,
    connected,
    isPaused,
    setIsPaused,
    status,
    clearSessions,
    toggleBookmark,
    refetchStatus,
    pendingBreakpoints,
    systemProxyEnabled,
    toggleSystemProxy,
    throttlePreset,
    changeThrottle,
    resumeBreakpoint,
    dropBreakpoint,
  } = useTrafficStream();

  const [selectedSessionId, setSelectedSessionId] = useState<string | null>(null);
  const [diffSelection, setDiffSelection] = useState<string[]>([]);

  // Filters
  const [searchQuery, setSearchQuery] = useState<string>('');
  const [methodFilter, setMethodFilter] = useState<string>('ALL');
  const [statusFilter, setStatusFilter] = useState<string>('ALL');
  const [protocolFilter, setProtocolFilter] = useState<string>('ALL');

  // Modals
  const [diffModalOpen, setDiffModalOpen] = useState<boolean>(false);
  const [rulesModalOpen, setRulesModalOpen] = useState<boolean>(false);
  const [caModalOpen, setCaModalOpen] = useState<boolean>(false);
  const [exportModalOpen, setExportModalOpen] = useState<boolean>(false);
  const [breakpointModalOpen, setBreakpointModalOpen] = useState<boolean>(false);

  // Close all modals helper for Esc key
  const closeAllModals = () => {
    setDiffModalOpen(false);
    setRulesModalOpen(false);
    setCaModalOpen(false);
    setExportModalOpen(false);
    setBreakpointModalOpen(false);
  };

  const toggleDiffSelection = (id: string) => {
    setDiffSelection((prev) => {
      if (prev.includes(id)) {
        return prev.filter((item) => item !== id);
      }
      if (prev.length >= 2) {
        return [prev[1], id];
      }
      return [...prev, id];
    });
  };

  const handleSessionUpdated = (updatedSession: Session) => {
    setSelectedSessionId(updatedSession.id);
  };

  // Filtered session list
  const filteredSessions = useMemo(() => {
    return sessions.filter((s: SessionSummary) => {
      if (methodFilter !== 'ALL' && s.method.toUpperCase() !== methodFilter) {
        return false;
      }

      if (statusFilter !== 'ALL') {
        const prefix = statusFilter[0];
        const codeStr = s.statusCode.toString();
        if (codeStr[0] !== prefix) {
          return false;
        }
      }

      if (protocolFilter !== 'ALL') {
        if (!s.protocol.toLowerCase().includes(protocolFilter.toLowerCase())) {
          return false;
        }
      }

      if (searchQuery.trim()) {
        const q = searchQuery.toLowerCase();
        const matchesUrl = s.url.toLowerCase().includes(q);
        const matchesHost = s.host.toLowerCase().includes(q);
        const matchesPath = s.path.toLowerCase().includes(q);
        const matchesStatus = s.statusText.toLowerCase().includes(q);
        if (!matchesUrl && !matchesHost && !matchesPath && !matchesStatus) {
          return false;
        }
      }

      return true;
    });
  }, [sessions, methodFilter, statusFilter, protocolFilter, searchQuery]);

  // Global Keyboard Shortcuts
  useKeyboardShortcuts({
    sessions: filteredSessions,
    selectedSessionId,
    setSelectedSessionId,
    isPaused,
    setIsPaused,
    onClear: clearSessions,
    onCloseModals: closeAllModals,
  });

  const activeBreakpoint = pendingBreakpoints.length > 0 ? pendingBreakpoints[0] : null;

  return (
    <div className="flex flex-col h-screen w-screen overflow-hidden bg-dark-900 text-slate-100 font-sans">
      <Navbar
        status={status}
        connected={connected}
        isPaused={isPaused}
        setIsPaused={setIsPaused}
        onClear={clearSessions}
        searchQuery={searchQuery}
        setSearchQuery={setSearchQuery}
        methodFilter={methodFilter}
        setMethodFilter={setMethodFilter}
        statusFilter={statusFilter}
        setStatusFilter={setStatusFilter}
        protocolFilter={protocolFilter}
        setProtocolFilter={setProtocolFilter}
        selectedCount={diffSelection.length}
        onOpenDiff={() => setDiffModalOpen(true)}
        onOpenRules={() => setRulesModalOpen(true)}
        onOpenCA={() => setCaModalOpen(true)}
        onOpenExport={() => setExportModalOpen(true)}
        systemProxyEnabled={systemProxyEnabled}
        onToggleSystemProxy={toggleSystemProxy}
        throttlePreset={throttlePreset}
        onChangeThrottle={changeThrottle}
        pendingBreakpointsCount={pendingBreakpoints.length}
        onOpenBreakpoints={() => setBreakpointModalOpen(true)}
      />

      <div className="flex-1 flex overflow-hidden relative">
        <PacketStreamTable
          sessions={filteredSessions}
          selectedSessionId={selectedSessionId}
          onSelectSession={(id) => setSelectedSessionId(id)}
          diffSelection={diffSelection}
          onToggleDiffSelection={toggleDiffSelection}
          onToggleBookmark={toggleBookmark}
        />

        {selectedSessionId && (
          <RequestDetailView
            sessionId={selectedSessionId}
            onClose={() => setSelectedSessionId(null)}
            onSessionUpdated={handleSessionUpdated}
          />
        )}
      </div>

      {diffModalOpen && diffSelection.length === 2 && (
        <DiffModal
          sessionIds={[diffSelection[0], diffSelection[1]]}
          onClose={() => setDiffModalOpen(false)}
        />
      )}

      {rulesModalOpen && (
        <RuleEditorModal
          onClose={() => setRulesModalOpen(false)}
          onRulesChanged={refetchStatus}
        />
      )}

      {caModalOpen && (
        <CAInstallerModal
          status={status}
          onClose={() => setCaModalOpen(false)}
          onRefreshStatus={refetchStatus}
        />
      )}

      {exportModalOpen && (
        <ExportModal
          onClose={() => setExportModalOpen(false)}
          totalSessions={sessions.length}
        />
      )}

      {(breakpointModalOpen || pendingBreakpoints.length > 0) && activeBreakpoint && (
        <BreakpointModal
          breakpoint={activeBreakpoint}
          onResume={resumeBreakpoint}
          onDrop={dropBreakpoint}
          onClose={() => setBreakpointModalOpen(false)}
        />
      )}
    </div>
  );
}
