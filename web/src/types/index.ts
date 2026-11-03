export interface TimingInfo {
  blocked: number;
  dns: number;
  connect: number;
  ssl: number;
  send: number;
  wait: number;
  receive: number;
  total: number;
}

export interface WebSocketFrame {
  index: number;
  timestamp: string;
  direction: 'outbound' | 'inbound';
  opcode: number;
  opcodeName: string;
  payloadText: string;
  length: number;
  isBinary: boolean;
}

export interface SSEEvent {
  index: number;
  timestamp: string;
  event: string;
  data: string;
  id: string;
  retry: number;
}

export interface GRPCWebFrame {
  index: number;
  timestamp: string;
  isTrailer: boolean;
  length: number;
  payloadText: string;
  trailers?: Record<string, string[]>;
}

export interface SessionSummary {
  id: string;
  index: number;
  timestamp: string;
  method: string;
  url: string;
  scheme: string;
  host: string;
  path: string;
  protocol: string;
  statusCode: number;
  statusText: string;
  contentType: string;
  requestSize: number;
  responseSize: number;
  durationMs: number;
  error?: string;
  modified: boolean;
  bookmarked: boolean;
  isStreaming: boolean;
}

export interface Session extends SessionSummary {
  query: Record<string, string>;
  clientIP: string;
  remoteIP: string;
  tlsVersion?: string;
  tlsCipher?: string;
  requestHeaders: Record<string, string[]>;
  requestBody?: string;
  requestBodyStr?: string;
  responseHeaders: Record<string, string[]>;
  responseBody?: string;
  responseBodyStr?: string;
  timings: TimingInfo;
  webSocketFrames?: WebSocketFrame[];
  sseEvents?: SSEEvent[];
  grpcWebFrames?: GRPCWebFrame[];
}

export interface RuleMatch {
  urlPattern: string;
  method: string;
  headers?: Record<string, string>;
  isRegex?: boolean;
}

export interface RuleAction {
  overrideStatus?: number;
  overrideBody?: string;
  setHeaders?: Record<string, string>;
  removeHeaders?: string[];
  delayMs?: number;
  rateLimitKbps?: number;
  isBreakpoint?: boolean;
  mapLocalPath?: string;
  mapRemoteURL?: string;
  sslPassthrough?: boolean;
}

export interface PendingBreakpoint {
  id: string;
  sessionId: string;
  url: string;
  method: string;
  headers: Record<string, string[]>;
  body: string;
  createdAt: string;
}

export interface SystemProxyStatus {
  enabled: boolean;
  address: string;
}

export interface ThrottleConfig {
  delayMs: number;
  rateLimitKbps: number;
}

export interface Rule {
  id: string;
  name: string;
  enabled: boolean;
  match: RuleMatch;
  action: RuleAction;
  createdAt: string;
}

export interface HeaderDiff {
  name: string;
  kind: 'added' | 'removed' | 'modified' | 'unchanged';
  valueOld?: string;
  valueNew?: string;
}

export interface BodyFieldDiff {
  path: string;
  kind: 'added' | 'removed' | 'modified' | 'unchanged';
  valueOld?: any;
  valueNew?: any;
}

export interface DiffReport {
  session1Id: string;
  session2Id: string;
  url1: string;
  url2: string;
  method1: string;
  method2: string;
  status1: number;
  status2: number;
  durationMs1: number;
  durationMs2: number;
  size1: number;
  size2: number;
  headerDiffs: HeaderDiff[];
  bodyDiffs: BodyFieldDiff[];
  rawBody1: string;
  rawBody2: string;
  isJson: boolean;
  totalChanges: number;
}

export interface ServerStatus {
  status: string;
  uptimeSeconds: number;
  proxyAddress: string;
  totalSessions: number;
  activeRules: number;
  isCATrusted: boolean;
  caCertPath: string;
}
