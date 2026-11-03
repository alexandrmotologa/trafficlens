import React, { useState } from 'react';
import { X, ShieldCheck, ShieldAlert, Download, Terminal, Smartphone, Monitor } from 'lucide-react';
import { ServerStatus } from '../types';

interface CAInstallerModalProps {
  status: ServerStatus | null;
  onClose: () => void;
  onRefreshStatus: () => void;
}

export const CAInstallerModal: React.FC<CAInstallerModalProps> = ({
  status,
  onClose,
  onRefreshStatus,
}) => {
  const [installing, setInstalling] = useState<boolean>(false);
  const [installResult, setInstallResult] = useState<{ success: boolean; msg: string } | null>(null);

  const handleInstallOS = async () => {
    try {
      setInstalling(true);
      setInstallResult(null);
      const res = await fetch('/api/v1/ca/trust', { method: 'POST' });
      const data = await res.json();
      if (res.ok && data.success) {
        setInstallResult({ success: true, msg: 'Root CA successfully installed into OS trust store!' });
        onRefreshStatus();
      } else {
        setInstallResult({
          success: false,
          msg: data.error || 'Failed to install. Administrative privileges may be required.',
        });
      }
    } catch (err: any) {
      setInstallResult({ success: false, msg: err.message });
    } finally {
      setInstalling(false);
    }
  };

  return (
    <div className="fixed inset-0 bg-black/70 backdrop-blur-xs flex items-center justify-center p-4 z-50 select-none">
      <div className="bg-dark-800 border border-dark-600 rounded-lg w-full max-w-2xl flex flex-col shadow-2xl font-mono text-xs overflow-hidden">
        {/* Modal Header */}
        <div className="h-12 border-b border-dark-600 px-4 flex items-center justify-between bg-dark-900/60 shrink-0">
          <div className="flex items-center gap-2 text-white font-sans font-semibold">
            <ShieldCheck className="w-4 h-4 text-emerald-400" />
            <span>Root CA Certificate &amp; Trust Helper</span>
          </div>
          <button
            onClick={onClose}
            className="p-1 rounded text-slate-400 hover:text-white hover:bg-dark-700"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Modal Body */}
        <div className="p-4 flex flex-col gap-4 max-h-[80vh] overflow-auto select-text">
          {/* Status Box */}
          <div
            className={`p-3.5 rounded border flex items-center justify-between ${
              status?.isCATrusted
                ? 'bg-emerald-950/40 border-emerald-800 text-emerald-300'
                : 'bg-amber-950/40 border-amber-800 text-amber-300'
            }`}
          >
            <div className="flex items-center gap-2.5">
              {status?.isCATrusted ? (
                <ShieldCheck className="w-5 h-5 text-emerald-400" />
              ) : (
                <ShieldAlert className="w-5 h-5 text-amber-400" />
              )}
              <div>
                <div className="font-bold text-[12px]">
                  {status?.isCATrusted
                    ? 'Root CA is Trusted on Host OS'
                    : 'Root CA is NOT Trusted on Host OS'}
                </div>
                <div className="text-[10px] text-slate-400 mt-0.5">
                  Path: {status?.caCertPath || '~/.trafficlens/ca.crt'}
                </div>
              </div>
            </div>

            <div className="flex items-center gap-2">
              <button
                onClick={handleInstallOS}
                disabled={installing}
                className="px-3 py-1.5 bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-white rounded font-sans font-medium transition-colors"
              >
                {installing ? 'Installing...' : '1-Click OS Trust'}
              </button>

              <a
                href="/api/v1/ca/download"
                download="trafficlens-ca.crt"
                className="flex items-center gap-1 px-3 py-1.5 bg-dark-700 hover:bg-dark-600 border border-dark-600 text-slate-200 rounded font-sans font-medium transition-colors"
              >
                <Download className="w-3.5 h-3.5" />
                <span>Download .crt</span>
              </a>
            </div>
          </div>

          {installResult && (
            <div
              className={`p-2.5 rounded border text-[11px] ${
                installResult.success
                  ? 'bg-emerald-950 border-emerald-800 text-emerald-300'
                  : 'bg-rose-950 border-rose-800 text-rose-300'
              }`}
            >
              {installResult.msg}
            </div>
          )}

          {/* Setup Guides */}
          <div className="flex flex-col gap-3 font-sans">
            <h4 className="text-slate-400 text-[11px] uppercase font-bold tracking-wider font-mono">
              Manual Installation &amp; Mobile Setup Guides
            </h4>

            {/* Mobile Devices & Emulators */}
            <div className="p-3 bg-dark-900 rounded border border-dark-600/60">
              <div className="flex items-center gap-1.5 font-bold text-sky-400 mb-2">
                <Smartphone className="w-4 h-4" />
                <span>iOS &amp; Android Mobile Devices (Wi-Fi / Emulators)</span>
              </div>
              <ol className="list-decimal list-inside text-slate-300 space-y-1.5 text-[11px]">
                <li>Configure your mobile Wi-Fi manual proxy to this machine's IP on port <strong className="text-white">9090</strong>.</li>
                <li>Open Safari or Chrome on your phone and browse to: <code className="bg-dark-800 px-1 py-0.5 rounded text-sky-300 font-mono">http://traffic.lens/ca.crt</code></li>
                <li>
                  <strong>On iOS</strong>: Settings &gt; Profile Downloaded &gt; Install. Then go to Settings &gt; General &gt; About &gt; Certificate Trust Settings &gt; enable full trust for TrafficLens.
                </li>
                <li>
                  <strong>On Android</strong>: Settings &gt; Security &gt; Encryption &amp; Credentials &gt; Install a certificate &gt; CA certificate.
                </li>
              </ol>
            </div>

            {/* Desktop CLI Instructions */}
            <div className="p-3 bg-dark-900 rounded border border-dark-600/60">
              <div className="flex items-center gap-1.5 font-bold text-slate-300 mb-2">
                <Terminal className="w-4 h-4 text-emerald-400" />
                <span>Command Line CLI Helper</span>
              </div>
              <div className="text-slate-400 text-[11px] mb-1">
                You can trust the certificate directly from your terminal using TrafficLens CLI:
              </div>
              <pre className="bg-dark-800 p-2 rounded text-emerald-300 font-mono text-[11px]">
                trafficlens ca trust
              </pre>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};
