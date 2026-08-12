import { getAccessToken } from '@/utils/auth';
import request, { getApiUrl } from '@/utils/request';

export type AgentStage = 'outline' | 'draft';

export interface AgentStreamRequest {
  stage: AgentStage;
  materials: string;
  brief: string;
  outline?: string;
}

export interface AgentStreamHandlers {
  onStart?: (stage: AgentStage) => void;
  onToken: (content: string) => void;
  onDone?: (stage: AgentStage) => void;
}

export interface AdminAgentActionPlan {
  capability: string;
  label: string;
  detail: string;
  scope: string;
  requires_confirmation: boolean;
  extracted?: Record<string, string>;
}

export interface AdminAgentInterpretation {
  intent: string;
  summary: string;
  missing_fields?: string[];
  action: AdminAgentActionPlan;
}

export interface AdminAgentResearchItem {
  title: string;
  url: string;
  snippet: string;
}

export interface AdminAgentResearchResponse {
  query: string;
  results: AdminAgentResearchItem[];
}

export function interpretAdminOperation(data: {
  message: string;
  current_page: string;
  research_context?: string;
}): Promise<AdminAgentInterpretation> {
  return request.post('/admin/ai/admin-agent/interpret', data);
}

export function researchAdminOperation(data: { query: string }): Promise<AdminAgentResearchResponse> {
  return request.post('/admin/ai/admin-agent/research', data);
}

/**
 * Consume the admin Agent SSE endpoint. AbortController cancellation is
 * supported so a user can stop a long generation without losing the text
 * already received.
 */
export async function streamAgentGeneration(
  data: AgentStreamRequest,
  handlers: AgentStreamHandlers,
  signal?: AbortSignal
): Promise<void> {
  const token = getAccessToken();
  const response = await fetch(`${getApiUrl()}/admin/ai/agent/stream`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify(data),
    signal,
  });

  if (!response.ok) {
    const message = await response.text();
    let friendlyMessage = message;
    try {
      const payload = JSON.parse(message) as { message?: string };
      friendlyMessage = payload.message || friendlyMessage;
    } catch {
      // Keep the raw response when the server did not return JSON.
    }
    throw new Error(friendlyMessage || `Agent 请求失败（${response.status}）`);
  }
  if (!response.body) throw new Error('浏览器不支持流式响应');

  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let buffer = '';

  const handleEvent = (rawEvent: string) => {
    let event = 'message';
    let dataText = '';
    for (const line of rawEvent.split('\n')) {
      if (line.startsWith('event:')) event = line.slice(6).trim();
      if (line.startsWith('data:')) dataText += line.slice(5).trim();
    }
    if (!dataText) return;
    const payload = JSON.parse(dataText) as { stage?: AgentStage; content?: string; message?: string };
    if (event === 'start' && payload.stage) handlers.onStart?.(payload.stage);
    else if (event === 'token' && payload.content) handlers.onToken(payload.content);
    else if (event === 'done' && payload.stage) handlers.onDone?.(payload.stage);
    else if (event === 'error') throw new Error(payload.message || 'Agent 生成失败');
  };

  while (true) {
    const { done, value } = await reader.read();
    buffer += decoder.decode(value || new Uint8Array(), { stream: !done });
    const events = buffer.split('\n\n');
    buffer = events.pop() || '';
    for (const event of events) handleEvent(event);
    if (done) break;
  }
  if (buffer.trim()) handleEvent(buffer);
}
