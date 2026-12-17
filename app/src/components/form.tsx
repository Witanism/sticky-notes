// 画面で共通に使う入力欄・ボタン・エラー表示。
import { ActivityIndicator, Pressable, StyleSheet, Text, TextInput, type TextInputProps } from 'react-native';

import { ui } from '@/lib/theme';

export function Field(props: TextInputProps) {
  return <TextInput placeholderTextColor={ui.muted} {...props} style={[styles.input, props.style]} />;
}

type ButtonProps = {
  title: string;
  onPress: () => void;
  loading?: boolean;
  variant?: 'primary' | 'danger' | 'plain';
};

export function Button({ title, onPress, loading, variant = 'primary' }: ButtonProps) {
  const plain = variant === 'plain';
  return (
    <Pressable
      accessibilityRole="button"
      onPress={onPress}
      disabled={loading}
      style={({ pressed }) => [
        styles.button,
        plain ? styles.plain : { backgroundColor: variant === 'danger' ? ui.danger : ui.primary },
        (pressed || loading) && { opacity: 0.6 },
      ]}>
      {loading ? (
        <ActivityIndicator color={plain ? ui.primary : '#fff'} />
      ) : (
        <Text style={[styles.buttonText, plain && { color: ui.primary }]}>{title}</Text>
      )}
    </Pressable>
  );
}

export function ErrorText({ message }: { message: string | null }) {
  if (!message) return null;
  return (
    <Text accessibilityRole="alert" style={styles.error}>
      {message}
    </Text>
  );
}

const styles = StyleSheet.create({
  input: {
    borderWidth: 1,
    borderColor: ui.border,
    borderRadius: 8,
    paddingHorizontal: 12,
    paddingVertical: 10,
    fontSize: 16,
    backgroundColor: '#fff',
    color: ui.text,
  },
  button: {
    borderRadius: 8,
    paddingVertical: 12,
    alignItems: 'center',
    justifyContent: 'center',
    minHeight: 46,
  },
  plain: { backgroundColor: 'transparent' },
  buttonText: { color: '#fff', fontSize: 16, fontWeight: '600' },
  error: { color: ui.danger, fontSize: 14 },
});
