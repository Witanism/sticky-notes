// S01 ログイン（/login）
import { router } from 'expo-router';

import { AuthForm } from '@/components/auth-form';
import { useAuth } from '@/lib/auth';

export default function LoginScreen() {
  const { signIn } = useAuth();
  return (
    <AuthForm
      title="付箋"
      submitLabel="ログイン"
      onSubmit={signIn}
      switchLabel="アカウントを作成する"
      onSwitch={() => router.replace('/signup')}
    />
  );
}
