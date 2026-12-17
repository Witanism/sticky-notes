// API クライアント。設計書 2章「API一覧」の A01〜A09 を関数にしたもの。
import { API_URL } from './config';

export type Color = 'yellow' | 'pink' | 'blue' | 'green' | 'purple';

export type User = { id: string; email: string; createdAt: string };

export type Note = {
  id: string;
  body: string;
  color: Color;
  version: number;
  createdAt: string;
  updatedAt: string;
};

type AuthResponse = { token: string; user: User };

/** API がエラーを返したときの例外。画面は code で表示を分ける。 */
export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message);
  }
}

let token: string | null = null;
let onUnauthorized: () => void = () => {};

export function setToken(t: string | null) {
  token = t;
}

/** どのAPIでも401が返ったら呼ばれる（設計書：トークンを捨ててログイン画面へ）。 */
export function setUnauthorizedHandler(handler: () => void) {
  onUnauthorized = handler;
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = {};
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  if (token) headers['Authorization'] = `Bearer ${token}`;

  let res: Response;
  try {
    res = await fetch(`${API_URL}${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, 'network_error', 'サーバーに接続できません');
  }

  if (res.status === 204) return undefined as T;
  const data = await res.json().catch(() => null);
  if (!res.ok) {
    const code = data?.error?.code ?? 'unknown_error';
    // ログイン失敗（invalid_credentials）はセッション切れではないので除外する。
    if (res.status === 401 && code !== 'invalid_credentials') onUnauthorized();
    throw new ApiError(res.status, code, data?.error?.message ?? res.statusText);
  }
  return data as T;
}

export const api = {
  signup: (email: string, password: string) =>
    request<AuthResponse>('POST', '/api/v1/auth/signup', { email, password }), // A01
  login: (email: string, password: string) =>
    request<AuthResponse>('POST', '/api/v1/auth/login', { email, password }), // A02
  logout: () => request<void>('POST', '/api/v1/auth/logout'), // A03
  me: () => request<User>('GET', '/api/v1/me'), // A04
  listNotes: () => request<Note[]>('GET', '/api/v1/notes'), // A05
  createNote: (body: string, color: Color) =>
    request<Note>('POST', '/api/v1/notes', { body, color }), // A06
  getNote: (id: string) => request<Note>('GET', `/api/v1/notes/${id}`), // A07
  updateNote: (id: string, input: { body: string; color: Color; version: number }) =>
    request<Note>('PATCH', `/api/v1/notes/${id}`, input), // A08
  deleteNote: (id: string) => request<void>('DELETE', `/api/v1/notes/${id}`), // A09
};

/** エラーコードを利用者向けの文言にする。 */
export function errorMessage(e: unknown): string {
  if (!(e instanceof ApiError)) return '予期しないエラーが発生しました';
  switch (e.code) {
    case 'network_error':
      return 'サーバーに接続できません。通信状況を確認してください（サーバー起動直後は1分ほどかかることがあります）';
    case 'invalid_email':
      return 'メールアドレスの形式が正しくありません';
    case 'invalid_password':
      return 'パスワードは8文字以上（72バイト以下）にしてください';
    case 'email_taken':
      return 'このメールアドレスは登録済みです';
    case 'invalid_credentials':
      return 'メールアドレスかパスワードが違います';
    case 'invalid_body':
      return '本文は1〜2,000文字で入力してください';
    case 'note_not_found':
      return '付箋が見つかりません（削除された可能性があります）';
    case 'version_conflict':
      return '他の端末で更新されています。再読込してください';
    default:
      return `エラーが発生しました（${e.code}）`;
  }
}
