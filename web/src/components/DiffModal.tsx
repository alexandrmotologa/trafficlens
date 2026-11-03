import React, { useState, useEffect } from 'react';
import { X, GitCompare, ArrowRight } from 'lucide-react';
import { DiffReport } from '../types';

interface DiffModalProps {
  sessionIds: [string, string];
  onClose: () => void;
}

export const DiffModal: React.FC<DiffModalProps> = ({ sessionIds, onClose }) => {
  const [report, setReport] = useState<DiffReport | null>(null);
  const [loading, setLoading] = useState<boolean>(true);

  useEffect(() => {
    async function loadDiff() {
      try {
        setLoading(true);
        const res = await fetch(`/api/v1/diff?s1=${sessionIds[0]}&s2=${sessionIds[1]}`);
        if (res.ok) {
          const data = await res.json();
          setReport(data);
        }
      } catch (err) {
        console.error('Failed to load diff', err);
      } finally {
        setLoading(false);
      }
    }

    loadDiff();
  }, [sessionIds]);

  return (
    <div className="fixed inset-0 bg-black/70 backdrop-blur-xs flex items-center justify-center p-4 z-50 select-none">
      <div className="bg-dark-800 border border-dark-600 rounded-lg w-full max-w-5xl h-[85vh] flex flex-col shadow-2xl font-mono text-xs overflow-hidden">
        {/* Modal Header */}
        <div className="h-12 border-b border-dark-600 px-4 flex items-center justify-between bg-dark-900/60 shrink-0">
          <div className="flex items-center gap-2 text-white font-sans font-semibold">
            <GitCompare className="w-4 h-4 text-indigo-400" />
            <span>Side-by-Side Payload & Header Diff</span>
            {report && (
              <span className="ml-2 px-2 py-0.5 rounded-full text-[10px] bg-indigo-950 text-indigo-300 border border-indigo-800">
                {report.totalChanges} variances detected
              </span>
            )}
          </div>
          <button
            onClick={onClose}
            className="p-1 rounded text-slate-400 hover:text-white hover:bg-dark-700"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Modal Body */}
        {loading || !report ? (
          <div className="flex-1 flex items-center justify-center text-slate-500">
            Computing diff between sessions...
          </div>
        ) : (
          <div className="flex-1 overflow-auto p-4 flex flex-col gap-4 select-text">
            {/* Session Summary Headers */}
            <div className="grid grid-cols-2 gap-4">
              <div className="p-3 bg-dark-900 rounded border border-dark-600/60">
                <div className="text-slate-400 text-[10px] uppercase font-bold mb-1">Session A (Baseline)</div>
                <div className="font-bold text-sky-400 mb-1">{report.method1} {report.url1}</div>
                <div className="text-slate-300 text-[11px] flex gap-3">
                  <span>Status: <strong className="text-white">{report.status1}</strong></span>
                  <span>Duration: <strong className="text-white">{report.durationMs1}ms</strong></span>
                  <span>Size: <strong className="text-white">{report.size1} B</strong></span>
                </div>
              </div>

              <div className="p-3 bg-dark-900 rounded border border-dark-600/60">
                <div className="text-slate-400 text-[10px] uppercase font-bold mb-1">Session B (Comparison)</div>
                <div className="font-bold text-indigo-400 mb-1">{report.method2} {report.url2}</div>
                <div className="text-slate-300 text-[11px] flex gap-3">
                  <span>Status: <strong className="text-white">{report.status2}</strong></span>
                  <span>Duration: <strong className="text-white">{report.durationMs2}ms</strong></span>
                  <span>Size: <strong className="text-white">{report.size2} B</strong></span>
                </div>
              </div>
            </div>

            {/* Header Diffs */}
            {report.headerDiffs.length > 0 && (
              <div>
                <h4 className="text-slate-400 text-[10px] uppercase font-bold mb-1.5">
                  Header Variances ({report.headerDiffs.length})
                </h4>
                <div className="bg-dark-900 rounded border border-dark-600/60 overflow-hidden">
                  <table className="w-full text-left">
                    <thead className="bg-dark-800 text-slate-400 text-[10px]">
                      <tr>
                        <th className="py-1 px-3 w-1/4">Header</th>
                        <th className="py-1 px-3 w-16">Kind</th>
                        <th className="py-1 px-3 w-1/3">Value (Session A)</th>
                        <th className="py-1 px-3 w-1/3">Value (Session B)</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-dark-700/60">
                      {report.headerDiffs.map((h, i) => (
                        <tr
                          key={i}
                          className={
                            h.kind === 'added'
                              ? 'bg-emerald-950/30 text-emerald-300'
                              : h.kind === 'removed'
                              ? 'bg-rose-950/30 text-rose-300'
                              : 'bg-amber-950/30 text-amber-300'
                          }
                        >
                          <td className="py-1 px-3 font-semibold">{h.name}</td>
                          <td className="py-1 px-3 uppercase text-[9px] font-bold">{h.kind}</td>
                          <td className="py-1 px-3 text-slate-400">{h.valueOld || '-'}</td>
                          <td className="py-1 px-3 text-slate-200">{h.valueNew || '-'}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            )}

            {/* Body Diffs */}
            {report.bodyDiffs.length > 0 && (
              <div>
                <h4 className="text-slate-400 text-[10px] uppercase font-bold mb-1.5">
                  Payload Variances ({report.bodyDiffs.length})
                </h4>
                <div className="bg-dark-900 rounded border border-dark-600/60 overflow-hidden">
                  <table className="w-full text-left">
                    <thead className="bg-dark-800 text-slate-400 text-[10px]">
                      <tr>
                        <th className="py-1 px-3 w-1/3">JSON Path</th>
                        <th className="py-1 px-3 w-16">Kind</th>
                        <th className="py-1 px-3 w-1/3">Value A</th>
                        <th className="py-1 px-3 w-1/3">Value B</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-dark-700/60">
                      {report.bodyDiffs.map((b, i) => (
                        <tr
                          key={i}
                          className={
                            b.kind === 'added'
                              ? 'bg-emerald-950/30 text-emerald-300'
                              : b.kind === 'removed'
                              ? 'bg-rose-950/30 text-rose-300'
                              : 'bg-amber-950/30 text-amber-300'
                          }
                        >
                          <td className="py-1 px-3 font-semibold text-sky-300">{b.path}</td>
                          <td className="py-1 px-3 uppercase text-[9px] font-bold">{b.kind}</td>
                          <td className="py-1 px-3 text-slate-400 truncate max-w-xs">
                            {JSON.stringify(b.valueOld) ?? '-'}
                          </td>
                          <td className="py-1 px-3 text-slate-200 truncate max-w-xs">
                            {JSON.stringify(b.valueNew) ?? '-'}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            )}

            {/* Side-by-Side Raw Payloads */}
            <div>
              <h4 className="text-slate-400 text-[10px] uppercase font-bold mb-1.5">
                Side-by-Side Raw Response Bodies
              </h4>
              <div className="grid grid-cols-2 gap-4 h-64">
                <div className="bg-dark-900 border border-dark-600/60 rounded p-2 overflow-auto">
                  <pre className="text-slate-300 whitespace-pre-wrap break-all text-[10px]">
                    {formatIfJSON(report.rawBody1)}
                  </pre>
                </div>
                <div className="bg-dark-900 border border-dark-600/60 rounded p-2 overflow-auto">
                  <pre className="text-slate-300 whitespace-pre-wrap break-all text-[10px]">
                    {formatIfJSON(report.rawBody2)}
                  </pre>
                </div>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  );
};

function formatIfJSON(text: string) {
  try {
    return JSON.stringify(JSON.parse(text), null, 2);
  } catch {
    return text || '(empty)';
  }
}
