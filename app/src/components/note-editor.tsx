// S04 付箋編集。新規（note なし）と編集（note あり）で共用する。
import { router, Stack } from 'expo-router';
import { useState } from 'react';
import { Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';

import { Button, ErrorText, Field } from '@/components/form';
import { api, ApiError, errorMessage, type Color, type Note } from '@/lib/api';
import { confirm } from '@/lib/confirm';
import { colorKeys, noteColors, ui } from '@/lib/theme';

const MAX_BODY = 2000;

export function NoteEditor({ note, onReload }: { note?: Note; onReload?: () => void }) {
  const [body, setBody] = useState(note?.body ?? '');
  const [color, setColor] = useState<Color>(note?.color ?? 'yellow');
  const [error, setError] = useState<string | null>(null);
  const [conflict, setConflict] = useState(false);
  const [saving, setSaving] = useState(false);
  const [deleting, setDeleting] = useState(false);

  const length = [...body].length; // サロゲートペア（絵文字など）も1文字と数える

  const save = async () => {
    setError(null);
    if (body.trim().length === 0) return setError('本文を入力してください');
    if (length > MAX_BODY) return setError(`本文は${MAX_BODY}文字以内で入力してください`);
    setSaving(true);
    try {
      if (note) {
        await api.updateNote(note.id, { body, color, version: note.version });
      } else {
        await api.createNote(body, color);
      }
      router.back();
    } catch (e) {
      setConflict(e instanceof ApiError && e.code === 'version_conflict');
      setError(errorMessage(e));
    } finally {
      setSaving(false);
    }
  };

  const remove = async () => {
    if (!note) return;
    const ok = await confirm('付箋を削除しますか？', 'この操作は取り消せません。', '削除');
    if (!ok) return;
    setDeleting(true);
    try {
      await api.deleteNote(note.id);
      router.back();
    } catch (e) {
      setError(errorMessage(e));
      setDeleting(false);
    }
  };

  return (
    <ScrollView contentContainerStyle={styles.root} keyboardShouldPersistTaps="handled">
      <Stack.Screen options={{ title: note ? '付箋を編集' : '新しい付箋' }} />
      <Field
        value={body}
        onChangeText={setBody}
        placeholder="メモを入力"
        multiline
        autoFocus={!note}
        style={[styles.body, { backgroundColor: noteColors[color].bg }]}
        textAlignVertical="top"
      />
      <Text style={[styles.counter, length > MAX_BODY && { color: ui.danger }]}>
        {length} / {MAX_BODY}
      </Text>

      <View style={styles.colors} accessibilityRole="radiogroup">
        {colorKeys.map((c) => (
          <Pressable
            key={c}
            accessibilityRole="radio"
            accessibilityState={{ checked: c === color }}
            accessibilityLabel={noteColors[c].label}
            onPress={() => setColor(c)}
            style={[styles.swatch, { backgroundColor: noteColors[c].bg }, c === color && styles.selected]}
          />
        ))}
      </View>

      <ErrorText message={error} />
      {conflict && onReload ? <Button title="再読込" onPress={onReload} variant="plain" /> : null}
      <Button title="保存" onPress={save} loading={saving} />
      {note ? <Button title="削除" onPress={remove} loading={deleting} variant="danger" /> : null}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  root: { padding: 16, gap: 12, width: '100%', maxWidth: 640, alignSelf: 'center' },
  body: { minHeight: 220, fontSize: 17, lineHeight: 24 },
  counter: { alignSelf: 'flex-end', color: ui.muted, fontSize: 13 },
  colors: { flexDirection: 'row', gap: 12 },
  swatch: { width: 40, height: 40, borderRadius: 20, borderWidth: 1, borderColor: ui.border },
  selected: { borderWidth: 3, borderColor: ui.text },
});
