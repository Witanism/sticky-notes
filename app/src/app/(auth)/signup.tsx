// S02 新規登録（/signup）
import { router } from 'expo-router';

import { AuthForm } from '@/components/auth-form';
import { useAuth } from '@/lib/auth';

export default function SignupScreen() {
  const { signUp } = useAuth();
  return (
    <AuthForm
      title="アカウント作成"
      submitLabel="登録する"
      onSubmit={signUp}
      passwordHint="パスワードは8文字以上"
      switchLabel="ログイン画面へ戻る"
      onSwitch={() => router.replace('/login')}
    />
  );
}
