import React, { useState, useEffect } from 'react';
import { X, Plus, Trash2, Check, Sliders, AlertTriangle } from 'lucide-react';
import { Rule } from '../types';

interface RuleEditorModalProps {
  onClose: () => void;
  onRulesChanged: () => void;
}

export const RuleEditorModal: React.FC<RuleEditorModalProps> = ({ onClose, onRulesChanged }) => {
  const [rules, setRules] = useState<Rule[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [isEditing, setIsEditing] = useState<boolean>(false);

  // Form State
  const [ruleName, setRuleName] = useState<string>('');
  const [urlPattern, setUrlPattern] = useState<string>('*');
  const [method, setMethod] = useState<string>('ANY');
  const [overrideStatus, setOverrideStatus] = useState<string>('');
  const [overrideBody, setOverrideBody] = useState<string>('');
  const [delayMs, setDelayMs] = useState<string>('0');
  const [setCors, setSetCors] = useState<boolean>(false);
  const [mapLocalPath, setMapLocalPath] = useState<string>('');
  const [mapRemoteURL, setMapRemoteURL] = useState<string>('');
  const [isBreakpoint, setIsBreakpoint] = useState<boolean>(false);
  const [sslPassthrough, setSslPassthrough] = useState<boolean>(false);

  const loadRules = async () => {
    try {
      setLoading(true);
      const res = await fetch('/api/v1/rules');
      if (res.ok) {
        const data = await res.json();
        setRules(data);
      }
    } catch (err) {
      console.error('Failed to load rules', err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadRules();
  }, []);

  const handleToggle = async (rule: Rule) => {
    try {
      const updated = { ...rule, enabled: !rule.enabled };
      const res = await fetch(`/api/v1/rules/${rule.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(updated),
      });
      if (res.ok) {
        setRules((prev) => prev.map((r) => (r.id === rule.id ? updated : r)));
        onRulesChanged();
      }
    } catch (err) {
      console.error('Failed to toggle rule', err);
    }
  };

  const handleDelete = async (id: string) => {
    try {
      const res = await fetch(`/api/v1/rules/${id}`, { method: 'DELETE' });
      if (res.ok) {
        setRules((prev) => prev.filter((r) => r.id !== id));
        onRulesChanged();
      }
    } catch (err) {
      console.error('Failed to delete rule', err);
    }
  };

  const handleCreateRule = async (e: React.FormEvent) => {
    e.preventDefault();

    const headers: Record<string, string> = {};
    if (setCors) {
      headers['Access-Control-Allow-Origin'] = '*';
      headers['Access-Control-Allow-Methods'] = '*';
      headers['Access-Control-Allow-Headers'] = '*';
    }

    const payload: Partial<Rule> = {
      name: ruleName || 'New Rewrite Rule',
      enabled: true,
      match: {
        urlPattern: urlPattern || '*',
        method: method === 'ANY' ? '' : method,
      },
      action: {
        overrideStatus: overrideStatus ? parseInt(overrideStatus, 10) : undefined,
        overrideBody: overrideBody || undefined,
        delayMs: delayMs ? parseInt(delayMs, 10) : undefined,
        setHeaders: Object.keys(headers).length > 0 ? headers : undefined,
        mapLocalPath: mapLocalPath || undefined,
        mapRemoteURL: mapRemoteURL || undefined,
        isBreakpoint: isBreakpoint || undefined,
        sslPassthrough: sslPassthrough || undefined,
      },
    };

    try {
      const res = await fetch('/api/v1/rules', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
      });

      if (res.ok) {
        setIsEditing(false);
        resetForm();
        loadRules();
        onRulesChanged();
      }
    } catch (err) {
      console.error('Failed to save rule', err);
    }
  };

  const resetForm = () => {
    setRuleName('');
    setUrlPattern('*');
    setMethod('ANY');
    setOverrideStatus('');
    setOverrideBody('');
    setDelayMs('0');
    setSetCors(false);
    setMapLocalPath('');
    setMapRemoteURL('');
    setIsBreakpoint(false);
    setSslPassthrough(false);
  };

  const applyPreset = (preset: '500' | 'cors' | '3g' | '404' | 'mapLocal' | 'mapRemote' | 'passthrough' | 'breakpoint') => {
    resetForm();
    switch (preset) {
      case '500':
        setRuleName('Simulate 500 Outage');
        setOverrideStatus('500');
        setOverrideBody('{"error":"Internal Server Error","code":"SERVICE_UNAVAILABLE"}');
        break;
      case '404':
        setRuleName('Simulate 404 Not Found');
        setOverrideStatus('404');
        setOverrideBody('{"error":"Not Found"}');
        break;
      case 'cors':
        setRuleName('Bypass CORS Headers');
        setSetCors(true);
        break;
      case '3g':
        setRuleName('Slow 3G Simulation (500ms Delay)');
        setDelayMs('500');
        break;
      case 'mapLocal':
        setRuleName('Map Local JSON File');
        setUrlPattern('*://api.example.com/v1/user*');
        setMapLocalPath('C:/mock/data.json');
        break;
      case 'mapRemote':
        setRuleName('Map Remote to Localhost');
        setUrlPattern('*://api.production.com/*');
        setMapRemoteURL('http://localhost:3000');
        break;
      case 'passthrough':
        setRuleName('SSL Passthrough (Skip Decryption)');
        setUrlPattern('*://*.apple.com/*');
        setSslPassthrough(true);
        break;
      case 'breakpoint':
        setRuleName('Interactive Breakpoint (Pause & Edit)');
        setUrlPattern('*://api.example.com/checkout*');
        setIsBreakpoint(true);
        break;
    }
  };

  return (
    <div className="fixed inset-0 bg-black/70 backdrop-blur-xs flex items-center justify-center p-4 z-50 select-none">
      <div className="bg-dark-800 border border-dark-600 rounded-lg w-full max-w-3xl h-[80vh] flex flex-col shadow-2xl font-mono text-xs overflow-hidden">
        {/* Modal Header */}
        <div className="h-12 border-b border-dark-600 px-4 flex items-center justify-between bg-dark-900/60 shrink-0">
          <div className="flex items-center gap-2 text-white font-sans font-semibold">
            <Sliders className="w-4 h-4 text-purple-400" />
            <span>Rules &amp; Mock Engine</span>
          </div>
          <button
            onClick={onClose}
            className="p-1 rounded text-slate-400 hover:text-white hover:bg-dark-700"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Modal Content */}
        <div className="flex-1 overflow-auto p-4 flex flex-col gap-4 select-text">
          {!isEditing ? (
            <>
              <div className="flex justify-between items-center">
                <span className="text-slate-400">
                  Configure dynamic response overrides, mock fixtures, and latency delay.
                </span>
                <button
                  onClick={() => setIsEditing(true)}
                  className="flex items-center gap-1 px-3 py-1.5 bg-purple-600 hover:bg-purple-500 text-white rounded font-sans font-medium transition-colors"
                >
                  <Plus className="w-3.5 h-3.5" />
                  <span>Add Rule</span>
                </button>
              </div>

              {rules.length === 0 ? (
                <div className="bg-dark-900 border border-dark-600/60 rounded p-8 text-center text-slate-500 italic">
                  No active rules. Click "Add Rule" to intercept URLs, override status codes, or mock JSON responses.
                </div>
              ) : (
                <div className="flex flex-col gap-2">
                  {rules.map((r) => (
                    <div
                      key={r.id}
                      className={`p-3 bg-dark-900 rounded border transition-colors flex items-center justify-between ${
                        r.enabled ? 'border-dark-600' : 'border-dark-700 opacity-60'
                      }`}
                    >
                      <div className="flex flex-col gap-1">
                        <div className="flex items-center gap-2">
                          <span className="font-bold text-white text-[12px]">{r.name}</span>
                          <span className="bg-dark-800 text-slate-400 px-1.5 py-0.5 rounded text-[10px]">
                            {r.match.method || 'ANY'}
                          </span>
                          <span className="text-sky-300 font-mono text-[11px]">
                            {r.match.urlPattern}
                          </span>
                        </div>

                        <div className="flex items-center gap-3 text-slate-400 text-[10px]">
                          {r.action.overrideStatus && (
                            <span>
                              Override Status: <strong className="text-amber-400">{r.action.overrideStatus}</strong>
                            </span>
                          )}
                          {r.action.delayMs && r.action.delayMs > 0 && (
                            <span>
                              Delay: <strong className="text-emerald-400">{r.action.delayMs}ms</strong>
                            </span>
                          )}
                          {r.action.overrideBody && (
                            <span className="truncate max-w-xs text-purple-300">
                              Mock Body: {r.action.overrideBody.slice(0, 40)}...
                            </span>
                          )}
                        </div>
                      </div>

                      <div className="flex items-center gap-2">
                        <button
                          onClick={() => handleToggle(r)}
                          className={`px-2 py-1 rounded text-[10px] font-semibold uppercase ${
                            r.enabled
                              ? 'bg-emerald-950 text-emerald-400 border border-emerald-800'
                              : 'bg-dark-800 text-slate-500 border border-dark-600'
                          }`}
                        >
                          {r.enabled ? 'Enabled' : 'Disabled'}
                        </button>

                        <button
                          onClick={() => handleDelete(r.id)}
                          className="p-1 rounded text-slate-500 hover:text-rose-400 hover:bg-dark-800"
                        >
                          <Trash2 className="w-3.5 h-3.5" />
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </>
          ) : (
            /* Create Rule Form */
            <form onSubmit={handleCreateRule} className="flex flex-col gap-4">
              <div className="flex items-center justify-between border-b border-dark-600 pb-2">
                <span className="font-bold text-white text-sm">Create New Interception Rule</span>
                <div className="flex items-center gap-1.5 flex-wrap text-[10px]">
                  <span className="text-slate-400">Presets:</span>
                  <button
                    type="button"
                    onClick={() => applyPreset('500')}
                    className="px-2 py-0.5 rounded bg-rose-950/80 text-rose-300 border border-rose-800"
                  >
                    500 Error
                  </button>
                  <button
                    type="button"
                    onClick={() => applyPreset('cors')}
                    className="px-2 py-0.5 rounded bg-sky-950/80 text-sky-300 border border-sky-800"
                  >
                    CORS *
                  </button>
                  <button
                    type="button"
                    onClick={() => applyPreset('3g')}
                    className="px-2 py-0.5 rounded bg-amber-950/80 text-amber-300 border border-amber-800"
                  >
                    Slow 3G
                  </button>
                  <button
                    type="button"
                    onClick={() => applyPreset('mapLocal')}
                    className="px-2 py-0.5 rounded bg-emerald-950/80 text-emerald-300 border border-emerald-800"
                  >
                    Map Local
                  </button>
                  <button
                    type="button"
                    onClick={() => applyPreset('mapRemote')}
                    className="px-2 py-0.5 rounded bg-indigo-950/80 text-indigo-300 border border-indigo-800"
                  >
                    Map Remote
                  </button>
                  <button
                    type="button"
                    onClick={() => applyPreset('passthrough')}
                    className="px-2 py-0.5 rounded bg-slate-800 text-slate-300 border border-slate-700"
                  >
                    SSL Passthrough
                  </button>
                  <button
                    type="button"
                    onClick={() => applyPreset('breakpoint')}
                    className="px-2 py-0.5 rounded bg-amber-950/80 text-amber-300 border border-amber-800"
                  >
                    Breakpoint
                  </button>
                </div>
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-slate-400 mb-1">Rule Name</label>
                  <input
                    type="text"
                    value={ruleName}
                    onChange={(e) => setRuleName(e.target.value)}
                    placeholder="e.g. Mock Stripe Webhook Outage"
                    className="w-full bg-dark-900 border border-dark-600 rounded px-2.5 py-1.5 text-white"
                  />
                </div>

                <div>
                  <label className="block text-slate-400 mb-1">HTTP Method</label>
                  <select
                    value={method}
                    onChange={(e) => setMethod(e.target.value)}
                    className="w-full bg-dark-900 border border-dark-600 rounded px-2.5 py-1.5 text-white"
                  >
                    <option value="ANY">ANY (All Methods)</option>
                    <option value="GET">GET</option>
                    <option value="POST">POST</option>
                    <option value="PUT">PUT</option>
                    <option value="DELETE">DELETE</option>
                    <option value="PATCH">PATCH</option>
                  </select>
                </div>
              </div>

              <div>
                <label className="block text-slate-400 mb-1">URL Matcher (Glob Wildcard or Regex)</label>
                <input
                  type="text"
                  value={urlPattern}
                  onChange={(e) => setUrlPattern(e.target.value)}
                  placeholder="*://api.example.com/v1/users*"
                  className="w-full bg-dark-900 border border-dark-600 rounded px-2.5 py-1.5 text-sky-300 font-mono"
                />
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-slate-400 mb-1">Override Status Code (Optional)</label>
                  <input
                    type="number"
                    value={overrideStatus}
                    onChange={(e) => setOverrideStatus(e.target.value)}
                    placeholder="e.g. 500, 403, 404"
                    className="w-full bg-dark-900 border border-dark-600 rounded px-2.5 py-1.5 text-white"
                  />
                </div>

                <div>
                  <label className="block text-slate-400 mb-1">Injected Delay (Milliseconds)</label>
                  <input
                    type="number"
                    value={delayMs}
                    onChange={(e) => setDelayMs(e.target.value)}
                    placeholder="0"
                    className="w-full bg-dark-900 border border-dark-600 rounded px-2.5 py-1.5 text-white"
                  />
                </div>
              </div>

              <div>
                <label className="block text-slate-400 mb-1">Override Response Body (JSON or Text)</label>
                <textarea
                  rows={4}
                  value={overrideBody}
                  onChange={(e) => setOverrideBody(e.target.value)}
                  placeholder='{"mock": true, "error": "simulated"}'
                  className="w-full bg-dark-900 border border-dark-600 rounded p-2 text-purple-300 font-mono"
                />
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-slate-400 mb-1">Map Local File Path (Optional)</label>
                  <input
                    type="text"
                    value={mapLocalPath}
                    onChange={(e) => setMapLocalPath(e.target.value)}
                    placeholder="e.g. C:/mocks/users.json"
                    className="w-full bg-dark-900 border border-dark-600 rounded px-2.5 py-1.5 text-emerald-300 font-mono text-[11px]"
                  />
                </div>

                <div>
                  <label className="block text-slate-400 mb-1">Map Remote Destination (Optional)</label>
                  <input
                    type="text"
                    value={mapRemoteURL}
                    onChange={(e) => setMapRemoteURL(e.target.value)}
                    placeholder="e.g. http://localhost:3000"
                    className="w-full bg-dark-900 border border-dark-600 rounded px-2.5 py-1.5 text-indigo-300 font-mono text-[11px]"
                  />
                </div>
              </div>

              <div className="flex flex-col gap-2 pt-1 border-t border-dark-700">
                <div className="flex items-center gap-2">
                  <input
                    type="checkbox"
                    id="setCors"
                    checked={setCors}
                    onChange={(e) => setSetCors(e.target.checked)}
                    className="rounded bg-dark-700 border-dark-600 text-sky-500"
                  />
                  <label htmlFor="setCors" className="text-slate-300 cursor-pointer">
                    Inject CORS headers (<code className="text-sky-300">Access-Control-Allow-Origin: *</code>)
                  </label>
                </div>

                <div className="flex items-center gap-2">
                  <input
                    type="checkbox"
                    id="isBreakpoint"
                    checked={isBreakpoint}
                    onChange={(e) => setIsBreakpoint(e.target.checked)}
                    className="rounded bg-dark-700 border-dark-600 text-amber-500"
                  />
                  <label htmlFor="isBreakpoint" className="text-slate-300 cursor-pointer">
                    Enable Breakpoint (Pause in-flight requests for live inspection &amp; editing)
                  </label>
                </div>

                <div className="flex items-center gap-2">
                  <input
                    type="checkbox"
                    id="sslPassthrough"
                    checked={sslPassthrough}
                    onChange={(e) => setSslPassthrough(e.target.checked)}
                    className="rounded bg-dark-700 border-dark-600 text-slate-400"
                  />
                  <label htmlFor="sslPassthrough" className="text-slate-300 cursor-pointer">
                    SSL Passthrough (Bypass TLS MITM decryption; tunnel raw TCP)
                  </label>
                </div>
              </div>

              <div className="flex justify-end gap-2 pt-2 border-t border-dark-600">
                <button
                  type="button"
                  onClick={() => setIsEditing(false)}
                  className="px-3 py-1.5 bg-dark-700 border border-dark-600 text-slate-300 rounded hover:text-white"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  className="px-4 py-1.5 bg-purple-600 hover:bg-purple-500 text-white rounded font-sans font-medium"
                >
                  Save Rule
                </button>
              </div>
            </form>
          )}
        </div>
      </div>
    </div>
  );
};
