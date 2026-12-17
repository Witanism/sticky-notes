// Web 用：localStorage に保存する。
// XSS に弱いが、MVPは本人利用のため許容し、事業化時に見直す（設計書 2章）。
const KEY = 'sticky-notes.token';

export const tokenStorage = {
  get: async () => localStorage.getItem(KEY),
  set: async (token: string) => localStorage.setItem(KEY, token),
  clear: async () => localStorage.removeItem(KEY),
};
