import React, { useState } from 'react';
import { PauseCircle, Play, Ban, Edit3, X } from 'lucide-react';
import { PendingBreakpoint } from '../types';

interface BreakpointModalProps {
  breakpoint: PendingBreakpoint;
  onResume: (id: string, body: string, headers: Record<string, string>) => void;
  onDrop: (id: string) => void;
  onClose: () => void;
}

export const BreakpointModal: React.FC<BreakpointModalProps> = ({
  breakpoint,
  onResume,
  onDrop,
  onClose,
}) => {
  const [body, setBody] = useState<string>(breakpoint.body || '');
  const [headersText, setHeadersText] = useState<string>(() => {
    const list: string[] = [];
    if (breakpoint.headers) {
      for (const [k, v] of Object.entries(breakpoint.headers)) {
        list.push(`${k}: ${Array.isArray(v) ? v.join(', ') : v}`);
      }
    }
    return list.join('\n');
  });

  const handleResume = () => {
    const headersMap: Record<string, string> = {};
    for (const line of headersText.split('\n')) {
      const idx = line.indexOf(':');
      if (idx > 0) {
        const k = line.slice(0, idx).trim();
        const v = line.slice(idx + 1).trim();
        if (k) headersMap[k] = v;
      }
    }
    onResume(breakpoint.id, body, headersMap);
  };

  return (
    <div className="fixed inset-0 bg-black/75 backdrop-blur-xs flex items-center justify-center p-4 z-50 select-none">
      <div className="bg-dark-800 border-2 border-amber-600/80 rounded-lg w-full max-w-3xl flex flex-col shadow-2xl font-mono text-xs overflow-hidden animate-in fade-in zoom-in-95">
        {/* Header */}
        <div className="h-12 border-b border-dark-600 px-4 flex items-center justify-between bg-amber-950/40 shrink-0">
          <div className="flex items-center gap-2 text-amber-300 font-sans font-bold">
            <PauseCircle className="w-5 h-5 text-amber-400 animate-pulse" />
            <span>Breakpoint Triggered: In-Flight Request Suspended</span>
          </div>
          <button
            onClick={onClose}
            className="p-1 rounded text-slate-400 hover:text-white hover:bg-dark-700"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Content */}
        <div className="p-4 flex flex-col gap-3 max-h-[75vh] overflow-auto select-text font-sans">
          <div className="bg-dark-900 border border-dark-600 p-2.5 rounded font-mono text-[11px] flex items-center gap-2">
            <span className="font-bold text-sky-400">{breakpoint.method}</span>
            <span className="text-white truncate flex-1">{breakpoint.url}</span>
          </div>

          <div>
            <label className="block text-slate-400 font-semibold mb-1 text-[11px]">
              Headers (Editable, format: Key: Value)
            </label>
            <textarea
              rows={5}
              value={headersText}
              onChange={(e) => setHeadersText(e.target.value)}
              className="w-full bg-dark-900 border border-dark-600 rounded p-2 text-slate-200 font-mono text-[11px]"
            />
          </div>

          <div>
            <label className="block text-slate-400 font-semibold mb-1 text-[11px]">
              Payload Body (Editable)
            </label>
            <textarea
              rows={8}
              value={body}
              onChange={(e) => setBody(e.target.value)}
              className="w-full bg-dark-900 border border-dark-600 rounded p-2 text-sky-300 font-mono text-[11px]"
            />
          </div>

          {/* Action buttons */}
          <div className="flex justify-between items-center pt-2 border-t border-dark-600">
            <button
              onClick={() => onDrop(breakpoint.id)}
              className="flex items-center gap-1.5 px-3 py-1.5 bg-rose-950 hover:bg-rose-900 border border-rose-800 text-rose-300 rounded font-medium transition-colors"
            >
              <Ban className="w-4 h-4 text-rose-400" />
              <span>Drop Connection</span>
            </button>

            <button
              onClick={handleResume}
              className="flex items-center gap-1.5 px-4 py-1.5 bg-emerald-600 hover:bg-emerald-500 text-white rounded font-medium transition-colors shadow-lg shadow-emerald-950"
            >
              <Play className="w-4 h-4" />
              <span>Forward &amp; Resume</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};
