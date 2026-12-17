// ログイン必須の画面グループ（S03・S04）。未ログインならログイン画面へ移す。
import { Redirect, Stack } from 'expo-router';
import { ActivityIndicator, View } from 'react-native';

import { useAuth } from '@/lib/auth';

export default function AppLayout() {
  const { state } = useAuth();
  if (state.status === 'loading') {
    return (
      <View style={{ flex: 1, alignItems: 'center', justifyContent: 'center' }}>
        <ActivityIndicator />
      </View>
    );
  }
  if (state.status === 'signedOut') return <Redirect href="/login" />;
  return <Stack screenOptions={{ headerBackTitle: '戻る' }} />;
}
