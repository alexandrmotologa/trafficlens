import React from 'react';
import { Star, ShieldAlert } from 'lucide-react';
import { SessionSummary } from '../types';

interface PacketStreamTableProps {
  sessions: SessionSummary[];
  selectedSessionId: string | null;
  onSelectSession: (id: string) => void;
  diffSelection: string[];
  onToggleDiffSelection: (id: string) => void;
  onToggleBookmark: (id: string) => void;
}

export const PacketStreamTable: React.FC<PacketStreamTableProps> = ({
  sessions,
  selectedSessionId,
  onSelectSession,
  diffSelection,
  onToggleDiffSelection,
  onToggleBookmark,
}) => {
  const getMethodBadgeClass = (method: string) => {
    switch (method.toUpperCase()) {
      case 'GET':
        return 'text-emerald-400 bg-emerald-950/60 border-emerald-800';
      case 'POST':
        return 'text-sky-400 bg-sky-950/60 border-sky-800';
      case 'PUT':
        return 'text-amber-400 bg-amber-950/60 border-amber-800';
      case 'DELETE':
        return 'text-rose-400 bg-rose-950/60 border-rose-800';
      case 'PATCH':
        return 'text-purple-400 bg-purple-950/60 border-purple-800';
      default:
        return 'text-slate-400 bg-dark-700 border-dark-600';
    }
  };

  const getStatusBadgeClass = (code: number) => {
    if (code >= 200 && code < 300) {
      return 'text-emerald-400 bg-emerald-950/50';
    }
    if (code >= 300 && code < 400) {
      return 'text-sky-400 bg-sky-950/50';
    }
    if (code >= 400 && code < 500) {
      return 'text-amber-400 bg-amber-950/50';
    }
    if (code >= 500) {
      return 'text-rose-400 bg-rose-950/50';
    }
    return 'text-slate-400 bg-dark-700';
  };

  const formatSize = (bytes: number) => {
    if (bytes <= 0) return '0 B';
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  };

  return (
    <div className="flex-1 overflow-auto bg-dark-900 font-mono text-[11px]">
      <table className="w-full min-w-[720px] text-left border-collapse">
        <thead className="sticky top-0 bg-dark-800 text-slate-400 border-b border-dark-600 z-10 uppercase text-[10px] tracking-wider select-none">
          <tr>
            <th className="py-2 px-3 w-8 text-center">Diff</th>
            <th className="py-2 px-1 w-6 text-center">★</th>
            <th className="py-2 px-2 w-12 text-slate-500">#</th>
            <th className="py-2 px-2 w-16">Method</th>
            <th className="py-2 px-2 w-16">Status</th>
            <th className="py-2 px-2 w-20">Protocol</th>
            <th className="py-2 px-3 w-48">Host</th>
            <th className="py-2 px-3">Path</th>
            <th className="py-2 px-2 w-28">Type</th>
            <th className="py-2 px-2 w-20 text-right">Size</th>
            <th className="py-2 px-3 w-20 text-right">Time</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-dark-700/60">
          {sessions.length === 0 ? (
            <tr>
              <td colSpan={11} className="text-center py-16 text-slate-500 italic text-xs">
                No captured traffic yet. Configure your app or browser proxy to port 9090.
              </td>
            </tr>
          ) : (
            sessions.map((s) => {
              const isSelected = selectedSessionId === s.id;
              const isDiffSelected = diffSelection.includes(s.id);

              return (
                <tr
                  key={s.id}
                  onClick={() => onSelectSession(s.id)}
                  className={`cursor-pointer transition-colors ${
                    isSelected
                      ? 'bg-sky-950/70 border-l-2 border-sky-400 text-white'
                      : isDiffSelected
                      ? 'bg-indigo-950/40'
                      : 'hover:bg-dark-800/80 text-slate-300'
                  }`}
                >
                  {/* Diff checkbox */}
                  <td
                    className="py-1.5 px-3 text-center"
                    onClick={(e) => {
                      e.stopPropagation();
                      onToggleDiffSelection(s.id);
                    }}
                  >
                    <input
                      type="checkbox"
                      checked={isDiffSelected}
                      onChange={() => {}}
                      className="rounded bg-dark-700 border-dark-600 text-indigo-500 focus:ring-0 cursor-pointer"
                    />
                  </td>

                  {/* Bookmark Star */}
                  <td
                    className="py-1.5 px-1 text-center"
                    onClick={(e) => {
                      e.stopPropagation();
                      onToggleBookmark(s.id);
                    }}
                  >
                    <Star
                      className={`w-3.5 h-3.5 cursor-pointer transition-colors ${
                        s.bookmarked
                          ? 'fill-amber-400 text-amber-400'
                          : 'text-slate-600 hover:text-slate-400'
                      }`}
                    />
                  </td>

                  {/* Index */}
                  <td className="py-1.5 px-2 text-slate-500">{s.index}</td>

                  {/* Method */}
                  <td className="py-1.5 px-2 font-bold">
                    <span
                      className={`inline-block px-1.5 py-0.5 rounded border text-[10px] ${getMethodBadgeClass(
                        s.method
                      )}`}
                    >
                      {s.method}
                    </span>
                  </td>

                  {/* Status Code */}
                  <td className="py-1.5 px-2 font-semibold">
                    <span
                      className={`inline-block px-1.5 py-0.5 rounded text-[10px] ${getStatusBadgeClass(
                        s.statusCode
                      )}`}
                    >
                      {s.statusCode || '---'}
                    </span>
                  </td>

                  {/* Protocol */}
                  <td className="py-1.5 px-2 text-slate-400">
                    <span className="bg-dark-800 px-1.5 py-0.5 rounded border border-dark-600 text-[10px]">
                      {s.protocol.replace('HTTP/', 'H')}
                    </span>
                  </td>

                  {/* Host */}
                  <td className="py-1.5 px-3 truncate max-w-xs text-slate-300 font-medium">
                    {s.host}
                  </td>

                  {/* Path */}
                  <td className="py-1.5 px-3 truncate max-w-md text-slate-200">
                    <span className="font-mono">{s.path}</span>
                    {s.modified && (
                      <span className="ml-1.5 px-1 py-0.2 bg-purple-950/70 border border-purple-800 text-purple-300 rounded text-[9px]">
                        mocked
                      </span>
                    )}
                    {s.error && (
                      <span className="ml-1.5 px-1 py-0.2 bg-rose-950/70 border border-rose-800 text-rose-300 rounded text-[9px] inline-flex items-center gap-0.5">
                        <ShieldAlert className="w-2.5 h-2.5" /> error
                      </span>
                    )}
                  </td>

                  {/* MIME Content-Type */}
                  <td className="py-1.5 px-2 truncate max-w-[120px] text-slate-400">
                    {s.contentType ? s.contentType.split(';')[0] : '-'}
                  </td>

                  {/* Size */}
                  <td className="py-1.5 px-2 text-right text-slate-400">
                    {formatSize(s.responseSize)}
                  </td>

                  {/* Duration */}
                  <td className="py-1.5 px-3 text-right text-slate-400">
                    {s.durationMs > 0 ? `${s.durationMs}ms` : '-'}
                  </td>
                </tr>
              );
            })
          )}
        </tbody>
      </table>
    </div>
  );
};
