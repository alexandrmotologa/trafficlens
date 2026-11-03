import React, { useState, useEffect } from 'react';
import {
  X,
  Copy,
  Check,
  RotateCw,
  Terminal,
  ExternalLink,
  Clock,
  Layers,
  FileText,
  Binary,
  Radio,
  KeyRound,
  ShieldCheck,
  ShieldAlert,
} from 'lucide-react';
import { Session, WebSocketFrame } from '../types';

interface RequestDetailViewProps {
  sessionId: string;
  onClose: () => void;
  onSessionUpdated: (session: Session) => void;
}

export const RequestDetailView: React.FC<RequestDetailViewProps> = ({
  sessionId,
  onClose,
  onSessionUpdated,
}) => {
  const [session, setSession] = useState<Session | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  const [activeTab, setActiveTab] = useState<'overview' | 'headers' | 'payload' | 'reqBody' | 'ws' | 'grpc' | 'jwt'>('payload');
  const [payloadSubTab, setPayloadSubTab] = useState<'json' | 'raw' | 'hex'>('json');
  const [copiedCurl, setCopiedCurl] = useState<boolean>(false);
  const [copiedUrl, setCopiedUrl] = useState<boolean>(false);
  const [replaying, setReplaying] = useState<boolean>(false);

  useEffect(() => {
    let active = true;

    async function loadDetail() {
      try {
        setLoading(true);
        const res = await fetch(`/api/v1/sessions/${sessionId}`);
        if (res.ok && active) {
          const data: Session = await res.json();
          setSession(data);
          if (data.protocol === 'WebSocket') {
            setActiveTab('ws');
          } else if (data.protocol === 'gRPC-Web') {
            setActiveTab('grpc');
          } else if (data.responseBody) {
            setActiveTab('payload');
          } else {
            setActiveTab('headers');
          }
        }
      } catch (err) {
        console.error('Failed to load session details', err);
      } finally {
        if (active) setLoading(false);
      }
    }

    loadDetail();
    return () => {
      active = false;
    };
  }, [sessionId]);

  const copyCurl = async () => {
    try {
      const res = await fetch(`/api/v1/sessions/${sessionId}/curl`);
      if (res.ok) {
        const data = await res.json();
        await navigator.clipboard.writeText(data.curl);
        setCopiedCurl(true);
        setTimeout(() => setCopiedCurl(false), 2000);
      }
    } catch (err) {
      console.error('Failed to copy cURL', err);
    }
  };

  const copyUrl = async () => {
    if (!session) return;
    await navigator.clipboard.writeText(session.url);
    setCopiedUrl(true);
    setTimeout(() => setCopiedUrl(false), 2000);
  };

  const replayRequest = async () => {
    try {
      setReplaying(true);
      const res = await fetch(`/api/v1/sessions/${sessionId}/replay`, { method: 'POST' });
      if (res.ok) {
        const newSession = await res.json();
        onSessionUpdated(newSession);
      }
    } catch (err) {
      console.error('Failed to replay request', err);
    } finally {
      setReplaying(false);
    }
  };

  if (loading && !session) {
    return (
      <div className="w-full absolute inset-0 z-20 md:static md:w-[520px] lg:w-[580px] border-l border-dark-600 bg-dark-800 p-6 flex items-center justify-center text-slate-500 font-mono text-xs">
        Loading session details...
      </div>
    );
  }

  if (!session) return null;

  const detectedJWT = findJWT(session);

  return (
    <div className="w-full absolute inset-0 z-20 md:static md:w-[520px] lg:w-[580px] border-l border-dark-600 bg-dark-800 flex flex-col h-full font-mono text-xs select-text shadow-2xl md:shadow-none">
      {/* Top Header */}
      <div className="p-3 border-b border-dark-600 bg-dark-900/50 flex flex-col gap-2">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2">
            <span className="font-bold text-sky-400 text-sm">{session.method}</span>
            <span
              className={`px-1.5 py-0.5 rounded text-[11px] font-semibold ${
                session.statusCode >= 200 && session.statusCode < 300
                  ? 'bg-emerald-950 text-emerald-400 border border-emerald-800'
                  : session.statusCode >= 400
                  ? 'bg-rose-950 text-rose-400 border border-rose-800'
                  : 'bg-dark-700 text-slate-300'
              }`}
            >
              {session.statusCode} {session.statusText}
            </span>
            <span className="text-slate-500 text-[11px]">{session.durationMs}ms</span>
          </div>

          <div className="flex items-center gap-1">
            <button
              onClick={copyCurl}
              className="flex items-center gap-1 px-2 py-1 rounded bg-dark-700 border border-dark-600 text-slate-300 hover:text-white hover:bg-dark-600 transition-colors"
              title="Copy as cURL"
            >
              {copiedCurl ? <Check className="w-3.5 h-3.5 text-emerald-400" /> : <Terminal className="w-3.5 h-3.5" />}
              <span>cURL</span>
            </button>

            <button
              onClick={replayRequest}
              disabled={replaying}
              className="flex items-center gap-1 px-2 py-1 rounded bg-dark-700 border border-dark-600 text-slate-300 hover:text-white hover:bg-dark-600 transition-colors"
              title="Replay request"
            >
              <RotateCw className={`w-3.5 h-3.5 ${replaying ? 'animate-spin text-sky-400' : ''}`} />
              <span>Replay</span>
            </button>

            <button
              onClick={onClose}
              className="p-1 rounded text-slate-400 hover:text-white hover:bg-dark-700 transition-colors"
            >
              <X className="w-4 h-4" />
            </button>
          </div>
        </div>

        {/* URL string with copy button */}
        <div className="flex items-center gap-1 bg-dark-900 border border-dark-600/80 rounded px-2 py-1 text-[11px] text-slate-300">
          <span className="truncate flex-1 font-mono">{session.url}</span>
          <button
            onClick={copyUrl}
            className="text-slate-400 hover:text-sky-400 p-0.5"
            title="Copy URL"
          >
            {copiedUrl ? <Check className="w-3.5 h-3.5 text-emerald-400" /> : <Copy className="w-3.5 h-3.5" />}
          </button>
        </div>
      </div>

      {/* Tab Navigation */}
      <div className="flex border-b border-dark-600 bg-dark-800/80 text-[11px] font-sans px-2">
        <button
          onClick={() => setActiveTab('payload')}
          className={`px-3 py-2 border-b-2 font-medium transition-colors ${
            activeTab === 'payload'
              ? 'border-sky-400 text-sky-400'
              : 'border-transparent text-slate-400 hover:text-slate-200'
          }`}
        >
          Response Body
        </button>
        <button
          onClick={() => setActiveTab('headers')}
          className={`px-3 py-2 border-b-2 font-medium transition-colors ${
            activeTab === 'headers'
              ? 'border-sky-400 text-sky-400'
              : 'border-transparent text-slate-400 hover:text-slate-200'
          }`}
        >
          Headers
        </button>
        <button
          onClick={() => setActiveTab('reqBody')}
          className={`px-3 py-2 border-b-2 font-medium transition-colors ${
            activeTab === 'reqBody'
              ? 'border-sky-400 text-sky-400'
              : 'border-transparent text-slate-400 hover:text-slate-200'
          }`}
        >
          Request Body
        </button>
        <button
          onClick={() => setActiveTab('overview')}
          className={`px-3 py-2 border-b-2 font-medium transition-colors ${
            activeTab === 'overview'
              ? 'border-sky-400 text-sky-400'
              : 'border-transparent text-slate-400 hover:text-slate-200'
          }`}
        >
          Overview
        </button>

        {session.protocol === 'WebSocket' && (
          <button
            onClick={() => setActiveTab('ws')}
            className={`px-3 py-2 border-b-2 font-medium transition-colors ${
              activeTab === 'ws'
                ? 'border-purple-400 text-purple-400'
                : 'border-transparent text-slate-400 hover:text-slate-200'
            }`}
          >
            WebSocket ({session.webSocketFrames?.length || 0})
          </button>
        )}

        {session.protocol === 'gRPC-Web' && (
          <button
            onClick={() => setActiveTab('grpc')}
            className={`px-3 py-2 border-b-2 font-medium transition-colors ${
              activeTab === 'grpc'
                ? 'border-amber-400 text-amber-400'
                : 'border-transparent text-slate-400 hover:text-slate-200'
            }`}
          >
            gRPC-Web
          </button>
        )}

        {detectedJWT && (
          <button
            onClick={() => setActiveTab('jwt')}
            className={`px-3 py-2 border-b-2 font-medium transition-colors flex items-center gap-1 ${
              activeTab === 'jwt'
                ? 'border-emerald-400 text-emerald-400'
                : 'border-transparent text-emerald-400/80 hover:text-emerald-300'
            }`}
          >
            <KeyRound className="w-3 h-3" />
            <span>JWT</span>
          </button>
        )}
      </div>

      {/* Tab Content */}
      <div className="flex-1 overflow-auto p-3 text-[11px]">
        {activeTab === 'payload' && (
          <div className="flex flex-col h-full gap-2">
            <div className="flex items-center justify-between border-b border-dark-600/50 pb-2">
              <div className="flex items-center gap-1">
                <button
                  onClick={() => setPayloadSubTab('json')}
                  className={`px-2 py-0.5 rounded text-[10px] ${
                    payloadSubTab === 'json'
                      ? 'bg-sky-950 text-sky-400 border border-sky-800'
                      : 'text-slate-400 hover:text-white'
                  }`}
                >
                  Formatted JSON
                </button>
                <button
                  onClick={() => setPayloadSubTab('raw')}
                  className={`px-2 py-0.5 rounded text-[10px] ${
                    payloadSubTab === 'raw'
                      ? 'bg-sky-950 text-sky-400 border border-sky-800'
                      : 'text-slate-400 hover:text-white'
                  }`}
                >
                  Raw Text
                </button>
                <button
                  onClick={() => setPayloadSubTab('hex')}
                  className={`px-2 py-0.5 rounded text-[10px] ${
                    payloadSubTab === 'hex'
                      ? 'bg-sky-950 text-sky-400 border border-sky-800'
                      : 'text-slate-400 hover:text-white'
                  }`}
                >
                  Hex Dump
                </button>
              </div>

              <span className="text-slate-500 text-[10px]">
                {session.responseSize} bytes
              </span>
            </div>

            <div className="flex-1 overflow-auto bg-dark-900 rounded border border-dark-600/60 p-2.5 font-mono">
              {!session.responseBody && !session.responseBodyStr ? (
                <div className="text-slate-500 italic py-4">No response payload</div>
              ) : payloadSubTab === 'json' ? (
                <JsonFormattedView content={session.responseBody || session.responseBodyStr || ''} />
              ) : payloadSubTab === 'raw' ? (
                <pre className="text-slate-300 whitespace-pre-wrap break-all">
                  {session.responseBody || session.responseBodyStr}
                </pre>
              ) : (
                <HexDumpView content={session.responseBody || session.responseBodyStr || ''} />
              )}
            </div>
          </div>
        )}

        {activeTab === 'reqBody' && (
          <div className="flex flex-col h-full gap-2">
            <div className="flex items-center justify-between border-b border-dark-600/50 pb-2">
              <span className="text-slate-400">Request Body ({session.requestSize} bytes)</span>
            </div>
            <div className="flex-1 overflow-auto bg-dark-900 rounded border border-dark-600/60 p-2.5 font-mono">
              {!session.requestBody && !session.requestBodyStr ? (
                <div className="text-slate-500 italic py-4">No request payload</div>
              ) : (
                <JsonFormattedView content={session.requestBody || session.requestBodyStr || ''} />
              )}
            </div>
          </div>
        )}

        {activeTab === 'headers' && (
          <div className="flex flex-col gap-4">
            {/* Query parameters */}
            {session.query && Object.keys(session.query).length > 0 && (
              <div>
                <h4 className="text-slate-400 font-semibold mb-1 uppercase tracking-wider text-[10px]">
                  Query Parameters
                </h4>
                <div className="bg-dark-900 rounded border border-dark-600/60 overflow-hidden">
                  <table className="w-full text-left">
                    <tbody className="divide-y divide-dark-700">
                      {Object.entries(session.query).map(([k, v]) => (
                        <tr key={k}>
                          <td className="py-1 px-2.5 text-sky-400 font-medium w-1/3 select-text">{k}</td>
                          <td className="py-1 px-2.5 text-slate-300 select-text">{v}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            )}

            {/* Request Headers */}
            <div>
              <h4 className="text-slate-400 font-semibold mb-1 uppercase tracking-wider text-[10px]">
                Request Headers
              </h4>
              <div className="bg-dark-900 rounded border border-dark-600/60 overflow-hidden">
                <table className="w-full text-left">
                  <tbody className="divide-y divide-dark-700">
                    {Object.entries(session.requestHeaders || {}).map(([k, v]) => (
                      <tr key={k}>
                        <td className="py-1 px-2.5 text-slate-400 font-medium w-1/3 select-text">{k}</td>
                        <td className="py-1 px-2.5 text-slate-300 select-text">{v.join(', ')}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>

            {/* Response Headers */}
            <div>
              <h4 className="text-slate-400 font-semibold mb-1 uppercase tracking-wider text-[10px]">
                Response Headers
              </h4>
              <div className="bg-dark-900 rounded border border-dark-600/60 overflow-hidden">
                <table className="w-full text-left">
                  <tbody className="divide-y divide-dark-700">
                    {Object.entries(session.responseHeaders || {}).map(([k, v]) => (
                      <tr key={k}>
                        <td className="py-1 px-2.5 text-slate-400 font-medium w-1/3 select-text">{k}</td>
                        <td className="py-1 px-2.5 text-slate-300 select-text">{v.join(', ')}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        )}

        {activeTab === 'overview' && (
          <div className="flex flex-col gap-4">
            <div>
              <h4 className="text-slate-400 font-semibold mb-2 uppercase tracking-wider text-[10px]">
                Connection & Security
              </h4>
              <div className="bg-dark-900 rounded border border-dark-600/60 p-2.5 grid grid-cols-2 gap-2 text-slate-300">
                <div>Scheme: <span className="text-white">{session.scheme.toUpperCase()}</span></div>
                <div>Protocol: <span className="text-white">{session.protocol}</span></div>
                <div>Host: <span className="text-white">{session.host}</span></div>
                <div>Client IP: <span className="text-white">{session.clientIP || '127.0.0.1'}</span></div>
                <div>TLS Version: <span className="text-white">{session.tlsVersion || 'TLS 1.3'}</span></div>
                <div>Duration: <span className="text-emerald-400 font-semibold">{session.durationMs}ms</span></div>
              </div>
            </div>

            <div>
              <h4 className="text-slate-400 font-semibold mb-2 uppercase tracking-wider text-[10px]">
                Timing Breakdown
              </h4>
              <div className="bg-dark-900 rounded border border-dark-600/60 p-2.5 flex flex-col gap-1.5">
                <div className="flex justify-between text-slate-400">
                  <span>Server TTFB</span>
                  <span className="text-white">{session.durationMs}ms</span>
                </div>
                <div className="w-full bg-dark-700 h-2 rounded overflow-hidden">
                  <div className="bg-sky-500 h-full w-full" />
                </div>
              </div>
            </div>
          </div>
        )}

        {activeTab === 'ws' && (
          <div className="flex flex-col gap-2">
            <h4 className="text-slate-400 font-semibold uppercase tracking-wider text-[10px]">
              WebSocket Frame Stream
            </h4>
            <div className="flex flex-col gap-1">
              {(!session.webSocketFrames || session.webSocketFrames.length === 0) ? (
                <div className="text-slate-500 italic py-4">No WebSocket frames captured</div>
              ) : (
                session.webSocketFrames.map((f, idx) => (
                  <div
                    key={idx}
                    className={`p-2 rounded border text-[11px] ${
                      f.direction === 'outbound'
                        ? 'bg-sky-950/40 border-sky-900/60'
                        : 'bg-emerald-950/40 border-emerald-900/60'
                    }`}
                  >
                    <div className="flex items-center justify-between mb-1">
                      <div className="flex items-center gap-1.5">
                        <span
                          className={`px-1 rounded text-[9px] font-bold ${
                            f.direction === 'outbound' ? 'bg-sky-900 text-sky-300' : 'bg-emerald-900 text-emerald-300'
                          }`}
                        >
                          {f.direction === 'outbound' ? '↑ CLIENT' : '↓ SERVER'}
                        </span>
                        <span className="text-slate-400 text-[10px]">{f.opcodeName}</span>
                      </div>
                      <span className="text-slate-500 text-[10px]">{f.length} B</span>
                    </div>
                    <pre className="text-slate-200 whitespace-pre-wrap break-all font-mono">
                      {f.payloadText}
                    </pre>
                  </div>
                ))
              )}
            </div>
          </div>
        )}

        {activeTab === 'grpc' && (
          <div className="flex flex-col gap-2">
            <h4 className="text-slate-400 font-semibold uppercase tracking-wider text-[10px]">
              gRPC-Web Frames
            </h4>
            {session.grpcWebFrames?.map((f, idx) => (
              <div key={idx} className="p-2 bg-dark-900 rounded border border-dark-600/60">
                <div className="flex justify-between text-slate-400 text-[10px] mb-1">
                  <span>Frame #{f.index} {f.isTrailer ? '(Trailers)' : '(Data)'}</span>
                  <span>{f.length} bytes</span>
                </div>
                <pre className="text-slate-200 whitespace-pre-wrap break-all">{f.payloadText}</pre>
              </div>
            ))}
          </div>
        )}

        {activeTab === 'jwt' && detectedJWT && (
          <JWTInspectorView token={detectedJWT} />
        )}
      </div>
    </div>
  );
};

function findJWT(session: Session): string | null {
  const jwtRegex = /eyJ[a-zA-Z0-9_-]{10,}\.eyJ[a-zA-Z0-9_-]{10,}\.[a-zA-Z0-9_-]+/g;

  // Check Authorization request header
  const authHeader = session.requestHeaders?.['Authorization']?.[0] || '';
  if (authHeader.startsWith('Bearer ')) {
    const token = authHeader.slice(7).trim();
    if (token.split('.').length === 3) return token;
  }

  // Check Cookie header
  const cookieHeader = session.requestHeaders?.['Cookie']?.[0] || '';
  const matchCookie = cookieHeader.match(jwtRegex);
  if (matchCookie) return matchCookie[0];

  // Check response body
  const bodyText = session.responseBody || session.responseBodyStr || '';
  const matchBody = bodyText.match(jwtRegex);
  if (matchBody) return matchBody[0];

  return null;
}

function parseBase64Url(str: string): string {
  let base64 = str.replace(/-/g, '+').replace(/_/g, '/');
  while (base64.length % 4) {
    base64 += '=';
  }
  return decodeURIComponent(
    atob(base64)
      .split('')
      .map((c) => '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2))
      .join('')
  );
}

function JWTInspectorView({ token }: { token: string }) {
  const [copied, setCopied] = useState(false);

  try {
    const parts = token.split('.');
    if (parts.length < 2) throw new Error('Invalid JWT format');

    const header = JSON.parse(parseBase64Url(parts[0]));
    const payload = JSON.parse(parseBase64Url(parts[1]));

    const now = Math.floor(Date.now() / 1000);
    const exp = payload.exp as number | undefined;
    const isExpired = exp ? exp < now : false;
    const expText = exp
      ? isExpired
        ? `Expired (${new Date(exp * 1000).toLocaleString()})`
        : `Valid (Expires ${new Date(exp * 1000).toLocaleString()})`
      : 'No expiration set';

    return (
      <div className="flex flex-col gap-3 font-mono text-[11px]">
        {/* Token status banner */}
        <div
          className={`p-2.5 rounded border flex items-center justify-between ${
            isExpired
              ? 'bg-rose-950/40 border-rose-800 text-rose-300'
              : 'bg-emerald-950/40 border-emerald-800 text-emerald-300'
          }`}
        >
          <div className="flex items-center gap-2">
            {isExpired ? <ShieldAlert className="w-4 h-4 text-rose-400" /> : <ShieldCheck className="w-4 h-4 text-emerald-400" />}
            <span className="font-bold">{expText}</span>
          </div>

          <button
            onClick={async () => {
              await navigator.clipboard.writeText(token);
              setCopied(true);
              setTimeout(() => setCopied(false), 2000);
            }}
            className="flex items-center gap-1 px-2 py-0.5 rounded bg-dark-700 hover:bg-dark-600 text-slate-300 text-[10px]"
          >
            {copied ? <Check className="w-3 h-3 text-emerald-400" /> : <Copy className="w-3 h-3" />}
            <span>{copied ? 'Copied' : 'Copy Token'}</span>
          </button>
        </div>

        {/* Decoded Header */}
        <div>
          <h4 className="text-slate-400 font-semibold mb-1 uppercase tracking-wider text-[10px]">
            Decoded Header (Algorithm &amp; Type)
          </h4>
          <div className="bg-dark-900 rounded border border-dark-600/60 p-2.5 text-sky-300">
            <pre className="whitespace-pre-wrap">{JSON.stringify(header, null, 2)}</pre>
          </div>
        </div>

        {/* Decoded Payload */}
        <div>
          <h4 className="text-slate-400 font-semibold mb-1 uppercase tracking-wider text-[10px]">
            Decoded Payload &amp; Claims
          </h4>
          <div className="bg-dark-900 rounded border border-dark-600/60 p-2.5 text-purple-300">
            <pre className="whitespace-pre-wrap">{JSON.stringify(payload, null, 2)}</pre>
          </div>
        </div>
      </div>
    );
  } catch (err: any) {
    return (
      <div className="p-4 text-rose-400 bg-dark-900 rounded border border-rose-800">
        Failed to parse JWT: {err.message}
      </div>
    );
  }
}

function JsonFormattedView({ content }: { content: string }) {
  try {
    const parsed = JSON.parse(content);
    return (
      <pre className="text-sky-300 whitespace-pre-wrap break-all">
        {JSON.stringify(parsed, null, 2)}
      </pre>
    );
  } catch {
    return <pre className="text-slate-300 whitespace-pre-wrap break-all">{content}</pre>;
  }
}

function HexDumpView({ content }: { content: string }) {
  const bytes = new TextEncoder().encode(content);
  const rows: { offset: string; hex: string; ascii: string }[] = [];

  for (let i = 0; i < bytes.length; i += 16) {
    const chunk = bytes.slice(i, i + 16);
    const offset = i.toString(16).padStart(8, '0');
    let hex = '';
    let ascii = '';

    for (let j = 0; j < 16; j++) {
      if (j < chunk.length) {
        hex += chunk[j].toString(16).padStart(2, '0') + ' ';
        ascii += chunk[j] >= 32 && chunk[j] <= 126 ? String.fromCharCode(chunk[j]) : '.';
      } else {
        hex += '   ';
      }
    }

    rows.push({ offset, hex: hex.trimEnd(), ascii });
  }

  return (
    <div className="font-mono text-[10px] leading-relaxed text-slate-300">
      {rows.map((r, i) => (
        <div key={i} className="flex gap-4">
          <span className="text-slate-500">{r.offset}</span>
          <span className="text-amber-300">{r.hex}</span>
          <span className="text-slate-400 border-l border-dark-700 pl-2">{r.ascii}</span>
        </div>
      ))}
    </div>
  );
}
