// ログイン不要の画面グループ（S01・S02）。
// ( ) で囲んだフォルダ名はURLに出ない。ログイン済みなら一覧へ移す。
import { Redirect, Stack } from 'expo-router';

import { useAuth } from '@/lib/auth';

export default function AuthLayout() {
  const { state } = useAuth();
  if (state.status === 'loading') return null;
  if (state.status === 'signedIn') return <Redirect href="/" />;
  return <Stack screenOptions={{ headerShown: false }} />;
}
