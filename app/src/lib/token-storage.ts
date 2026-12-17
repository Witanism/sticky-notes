// iOS・Android 用：トークンは OS の安全な保存領域（Keychain / Keystore）に置く。
// Web 用は token-storage.web.ts。Metro が拡張子 .web.ts を Web ビルドで自動的に優先する。
import * as SecureStore from 'expo-secure-store';

const KEY = 'sticky-notes.token';

export const tokenStorage = {
  get: () => SecureStore.getItemAsync(KEY),
  set: (token: string) => SecureStore.setItemAsync(KEY, token),
  clear: () => SecureStore.deleteItemAsync(KEY),
};
