import React from 'react';
import { X, Download, FileCode, Archive } from 'lucide-react';

interface ExportModalProps {
  onClose: () => void;
  totalSessions: number;
}

export const ExportModal: React.FC<ExportModalProps> = ({ onClose, totalSessions }) => {
  return (
    <div className="fixed inset-0 bg-black/70 backdrop-blur-xs flex items-center justify-center p-4 z-50 select-none">
      <div className="bg-dark-800 border border-dark-600 rounded-lg w-full max-w-lg flex flex-col shadow-2xl font-mono text-xs overflow-hidden">
        {/* Header */}
        <div className="h-12 border-b border-dark-600 px-4 flex items-center justify-between bg-dark-900/60 shrink-0">
          <div className="flex items-center gap-2 text-white font-sans font-semibold">
            <Download className="w-4 h-4 text-emerald-400" />
            <span>Export Captured Sessions ({totalSessions})</span>
          </div>
          <button
            onClick={onClose}
            className="p-1 rounded text-slate-400 hover:text-white hover:bg-dark-700"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Content */}
        <div className="p-4 flex flex-col gap-4 font-sans">
          {/* HAR 1.2 Export */}
          <div className="p-4 bg-dark-900 rounded border border-dark-600/60 flex items-center justify-between gap-3">
            <div className="flex items-start gap-3">
              <Archive className="w-6 h-6 text-sky-400 shrink-0 mt-0.5" />
              <div>
                <h4 className="font-bold text-white text-sm">HTTP Archive (HAR 1.2)</h4>
                <p className="text-slate-400 text-xs mt-0.5">
                  Standard format compatible with Charles Proxy, Proxyman, Postman, and Chrome DevTools.
                </p>
              </div>
            </div>

            <a
              href="/api/v1/export/har"
              download="trafficlens-export.har"
              className="px-3 py-1.5 bg-sky-600 hover:bg-sky-500 text-white rounded text-xs font-semibold shrink-0 transition-colors"
            >
              Export HAR
            </a>
          </div>

          {/* OpenAPI 3.0 Export */}
          <div className="p-4 bg-dark-900 rounded border border-dark-600/60 flex items-center justify-between gap-3">
            <div className="flex items-start gap-3">
              <FileCode className="w-6 h-6 text-emerald-400 shrink-0 mt-0.5" />
              <div>
                <h4 className="font-bold text-white text-sm">Auto-Generated OpenAPI 3.0</h4>
                <p className="text-slate-400 text-xs mt-0.5">
                  Infers REST API paths, parameters, request body schemas, and JSON response models.
                </p>
              </div>
            </div>

            <a
              href="/api/v1/export/openapi"
              download="openapi.json"
              className="px-3 py-1.5 bg-emerald-600 hover:bg-emerald-500 text-white rounded text-xs font-semibold shrink-0 transition-colors"
            >
              Export OpenAPI
            </a>
          </div>

          {/* Postman Collection v2.1 Export */}
          <div className="p-4 bg-dark-900 rounded border border-dark-600/60 flex items-center justify-between gap-3">
            <div className="flex items-start gap-3">
              <FileCode className="w-6 h-6 text-amber-400 shrink-0 mt-0.5" />
              <div>
                <h4 className="font-bold text-white text-sm">Postman Collection (v2.1.0)</h4>
                <p className="text-slate-400 text-xs mt-0.5">
                  Organized by domain into folders with headers, query params, and JSON bodies ready to import.
                </p>
              </div>
            </div>

            <a
              href="/api/v1/export/postman"
              download="trafficlens-postman-collection.json"
              className="px-3 py-1.5 bg-amber-600 hover:bg-amber-500 text-white rounded text-xs font-semibold shrink-0 transition-colors"
            >
              Export Postman
            </a>
          </div>
        </div>
      </div>
    </div>
  );
};
