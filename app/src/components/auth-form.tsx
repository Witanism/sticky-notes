// S01ログイン・S02新規登録で共通のフォーム。
import { useState } from 'react';
import { KeyboardAvoidingView, Platform, StyleSheet, Text, View } from 'react-native';

import { Button, ErrorText, Field } from '@/components/form';
import { errorMessage } from '@/lib/api';
import { ui } from '@/lib/theme';

type Props = {
  title: string;
  submitLabel: string;
  onSubmit: (email: string, password: string) => Promise<void>;
  switchLabel: string;
  onSwitch: () => void;
  passwordHint?: string;
};

export function AuthForm({ title, submitLabel, onSubmit, switchLabel, onSwitch, passwordHint }: Props) {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    setError(null);
    setLoading(true);
    try {
      await onSubmit(email, password);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoading(false);
    }
  };

  return (
    <KeyboardAvoidingView behavior={Platform.OS === 'ios' ? 'padding' : undefined} style={styles.root}>
      <View style={styles.card}>
        <Text style={styles.title}>{title}</Text>
        <Field
          placeholder="メールアドレス"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          autoComplete="email"
          keyboardType="email-address"
          inputMode="email"
        />
        <Field
          placeholder="パスワード"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          autoComplete="password"
          onSubmitEditing={submit}
        />
        {passwordHint ? <Text style={styles.hint}>{passwordHint}</Text> : null}
        <ErrorText message={error} />
        <Button title={submitLabel} onPress={submit} loading={loading} />
        <Button title={switchLabel} onPress={onSwitch} variant="plain" />
      </View>
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  root: { flex: 1, justifyContent: 'center', padding: 24, backgroundColor: ui.background },
  card: { gap: 12, width: '100%', maxWidth: 400, alignSelf: 'center' },
  title: { fontSize: 24, fontWeight: '700', color: ui.text, marginBottom: 8, textAlign: 'center' },
  hint: { fontSize: 13, color: ui.muted },
});
