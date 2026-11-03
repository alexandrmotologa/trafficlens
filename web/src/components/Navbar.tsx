import React from 'react';
import {
  Activity,
  Trash2,
  Pause,
  Play,
  ShieldCheck,
  ShieldAlert,
  GitCompare,
  Download,
  Sliders,
  Search,
  Globe,
  Gauge,
  PauseCircle,
  HelpCircle,
} from 'lucide-react';
import { ServerStatus } from '../types';

interface NavbarProps {
  status: ServerStatus | null;
  connected: boolean;
  isPaused: boolean;
  setIsPaused: (paused: boolean) => void;
  onClear: () => void;
  searchQuery: string;
  setSearchQuery: (q: string) => void;
  methodFilter: string;
  setMethodFilter: (m: string) => void;
  statusFilter: string;
  setStatusFilter: (s: string) => void;
  protocolFilter: string;
  setProtocolFilter: (p: string) => void;
  selectedCount: number;
  onOpenDiff: () => void;
  onOpenRules: () => void;
  onOpenCA: () => void;
  onOpenExport: () => void;
  systemProxyEnabled: boolean;
  onToggleSystemProxy: () => void;
  throttlePreset: string;
  onChangeThrottle: (preset: string) => void;
  pendingBreakpointsCount: number;
  onOpenBreakpoints: () => void;
}

export const Navbar: React.FC<NavbarProps> = ({
  status,
  connected,
  isPaused,
  setIsPaused,
  onClear,
  searchQuery,
  setSearchQuery,
  methodFilter,
  setMethodFilter,
  statusFilter,
  setStatusFilter,
  protocolFilter,
  setProtocolFilter,
  selectedCount,
  onOpenDiff,
  onOpenRules,
  onOpenCA,
  onOpenExport,
  systemProxyEnabled,
  onToggleSystemProxy,
  throttlePreset,
  onChangeThrottle,
  pendingBreakpointsCount,
  onOpenBreakpoints,
}) => {
  return (
    <header className="h-14 border-b border-dark-600 bg-dark-800 px-3 md:px-4 flex items-center justify-between gap-2 md:gap-3 text-xs shrink-0 select-none overflow-x-auto no-scrollbar">
      {/* Brand & Indicators */}
      <div className="flex items-center gap-2 md:gap-3 shrink-0">
        <div className="flex items-center gap-1.5 md:gap-2 font-bold text-sm tracking-wide text-white">
          <Activity className="w-5 h-5 text-sky-400 shrink-0" />
          <span className="hidden sm:inline">TrafficLens</span>
        </div>

        <div className="flex items-center gap-1.5 md:gap-2 pl-2 border-l border-dark-600">
          <div
            className={`flex items-center gap-1.5 px-2 py-0.5 rounded-full font-mono text-[11px] ${
              connected
                ? 'bg-emerald-950/80 text-emerald-400 border border-emerald-800'
                : 'bg-rose-950/80 text-rose-400 border border-rose-800'
            }`}
          >
            <span
              className={`w-1.5 h-1.5 rounded-full ${
                connected ? 'bg-emerald-400 animate-pulse' : 'bg-rose-400'
              }`}
            />
            {status?.proxyAddress || ':9090'}
          </div>

          {/* System Proxy 1-Click Toggle */}
          <button
            onClick={onToggleSystemProxy}
            className={`flex items-center gap-1.5 px-2 md:px-2.5 py-0.5 rounded border transition-colors ${
              systemProxyEnabled
                ? 'bg-sky-950/80 border-sky-600 text-sky-300 hover:bg-sky-900/80'
                : 'bg-dark-900 border-dark-600 text-slate-400 hover:text-white'
            }`}
            title="Toggle native operating system proxy routing"
          >
            <Globe className={`w-3.5 h-3.5 ${systemProxyEnabled ? 'text-sky-400 animate-spin-slow' : 'text-slate-500'}`} />
            <span className="hidden sm:inline">Sys Proxy: <strong>{systemProxyEnabled ? 'ON' : 'OFF'}</strong></span>
            <span className="sm:hidden font-mono font-bold text-[10px]">{systemProxyEnabled ? 'ON' : 'OFF'}</span>
          </button>

          {/* CA Trust Button */}
          <button
            onClick={onOpenCA}
            className={`flex items-center gap-1 px-2 py-0.5 rounded border transition-colors ${
              status?.isCATrusted
                ? 'border-emerald-800 bg-emerald-950/50 text-emerald-300 hover:bg-emerald-900/50'
                : 'border-amber-800 bg-amber-950/50 text-amber-300 hover:bg-amber-900/50'
            }`}
            title={status?.isCATrusted ? 'Root CA Trusted' : 'Root CA Not Trusted (Click to Install)'}
          >
            {status?.isCATrusted ? (
              <ShieldCheck className="w-3.5 h-3.5 text-emerald-400" />
            ) : (
              <ShieldAlert className="w-3.5 h-3.5 text-amber-400 animate-bounce" />
            )}
            <span>{status?.isCATrusted ? 'CA Trusted' : 'Install CA'}</span>
          </button>
        </div>
      </div>

      {/* Controls & Filter Bar */}
      <div className="flex items-center gap-2 flex-1 max-w-2xl mx-2">
        <div className="relative flex-1">
          <Search className="w-3.5 h-3.5 absolute left-2.5 top-1/2 -translate-y-1/2 text-slate-400" />
          <input
            id="searchInput"
            type="text"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search URL, host, or payload (Ctrl+K)..."
            className="w-full bg-dark-900 border border-dark-600 rounded pl-8 pr-3 py-1 text-slate-200 placeholder-slate-500 focus:outline-none focus:border-sky-500 transition-colors font-mono"
          />
          {searchQuery && (
            <button
              onClick={() => setSearchQuery('')}
              className="absolute right-2 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white"
            >
              ✕
            </button>
          )}
        </div>

        <select
          value={methodFilter}
          onChange={(e) => setMethodFilter(e.target.value)}
          className="bg-dark-900 border border-dark-600 rounded px-1.5 md:px-2 py-1 text-slate-200 focus:outline-none focus:border-sky-500 font-mono text-[11px] hidden sm:block"
        >
          <option value="ALL">All Methods</option>
          <option value="GET">GET</option>
          <option value="POST">POST</option>
          <option value="PUT">PUT</option>
          <option value="DELETE">DELETE</option>
          <option value="PATCH">PATCH</option>
          <option value="OPTIONS">OPTIONS</option>
        </select>

        <select
          value={statusFilter}
          onChange={(e) => setStatusFilter(e.target.value)}
          className="bg-dark-900 border border-dark-600 rounded px-1.5 md:px-2 py-1 text-slate-200 focus:outline-none focus:border-sky-500 font-mono text-[11px] hidden sm:block"
        >
          <option value="ALL">All Status</option>
          <option value="2xx">2xx Success</option>
          <option value="3xx">3xx Redirect</option>
          <option value="4xx">4xx Client Err</option>
          <option value="5xx">5xx Server Err</option>
        </select>

        {/* Throttler Preset Dropdown */}
        <div className="flex items-center gap-1 bg-dark-900 border border-dark-600 rounded px-1.5 py-0.5">
          <Gauge className={`w-3.5 h-3.5 ${throttlePreset !== 'none' ? 'text-amber-400' : 'text-slate-500'}`} />
          <select
            value={throttlePreset}
            onChange={(e) => onChangeThrottle(e.target.value)}
            className="bg-transparent text-slate-200 focus:outline-none font-mono text-[10px]"
            title="Global network throttling and latency profile"
          >
            <option value="none">No Throttle</option>
            <option value="slow3g">Slow 3G</option>
            <option value="fast3g">Fast 3G</option>
            <option value="4g">4G LTE</option>
            <option value="offline">Offline</option>
          </select>
        </div>
      </div>

      {/* Action Buttons */}
      <div className="flex items-center gap-1.5 shrink-0">
        {pendingBreakpointsCount > 0 && (
          <button
            onClick={onOpenBreakpoints}
            className="flex items-center gap-1 px-2 md:px-2.5 py-1 rounded bg-amber-600 border border-amber-500 text-white font-bold animate-pulse"
          >
            <PauseCircle className="w-3.5 h-3.5" />
            <span className="hidden sm:inline">Paused ({pendingBreakpointsCount})</span>
            <span className="sm:hidden">({pendingBreakpointsCount})</span>
          </button>
        )}

        <button
          onClick={() => setIsPaused(!isPaused)}
          className={`flex items-center gap-1 px-2 md:px-2.5 py-1 rounded border transition-colors ${
            isPaused
              ? 'bg-amber-600/20 border-amber-600 text-amber-300 hover:bg-amber-600/30'
              : 'bg-dark-700 border-dark-600 text-slate-200 hover:bg-dark-600 hover:text-white'
          }`}
          title={isPaused ? 'Resume recording (Space)' : 'Pause recording (Space)'}
        >
          {isPaused ? <Play className="w-3.5 h-3.5 text-amber-400" /> : <Pause className="w-3.5 h-3.5 text-sky-400" />}
          <span className="hidden md:inline">{isPaused ? 'Resume' : 'Pause'}</span>
        </button>

        <button
          onClick={onClear}
          className="p-1.5 rounded border border-dark-600 bg-dark-700 text-slate-300 hover:bg-rose-950/40 hover:text-rose-300 hover:border-rose-800 transition-colors"
          title="Clear all sessions (Backspace)"
        >
          <Trash2 className="w-3.5 h-3.5" />
        </button>

        <div className="h-4 w-[1px] bg-dark-600 mx-1 hidden sm:block" />

        <button
          onClick={onOpenDiff}
          disabled={selectedCount !== 2}
          className={`flex items-center gap-1 px-2 md:px-2.5 py-1 rounded border transition-colors ${
            selectedCount === 2
              ? 'bg-indigo-950/80 border-indigo-700 text-indigo-300 hover:bg-indigo-900'
              : 'bg-dark-700/50 border-dark-600 text-slate-500 cursor-not-allowed'
          }`}
          title={
            selectedCount === 2
              ? 'Compare the 2 selected sessions'
              : 'Select exactly 2 sessions to compare diff'
          }
        >
          <GitCompare className="w-3.5 h-3.5" />
          <span className="hidden md:inline">Diff {selectedCount > 0 ? `(${selectedCount}/2)` : ''}</span>
        </button>

        <button
          onClick={onOpenRules}
          className="flex items-center gap-1 px-2 md:px-2.5 py-1 rounded border border-dark-600 bg-dark-700 text-slate-200 hover:bg-dark-600 hover:text-white transition-colors"
          title="Rules & Mock Engine"
        >
          <Sliders className="w-3.5 h-3.5 text-purple-400" />
          <span className="hidden md:inline">Rules {status?.activeRules ? `(${status.activeRules})` : ''}</span>
        </button>

        <button
          onClick={onOpenExport}
          className="flex items-center gap-1 px-2 md:px-2.5 py-1 rounded border border-dark-600 bg-dark-700 text-slate-200 hover:bg-dark-600 hover:text-white transition-colors"
          title="Export HAR, OpenAPI, Postman"
        >
          <Download className="w-3.5 h-3.5 text-emerald-400" />
          <span className="hidden md:inline">Export</span>
        </button>
      </div>
    </header>
  );
};
