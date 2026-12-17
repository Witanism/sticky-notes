// S04 付箋編集・既存（/notes/[id]）。[id] はURLの一部を受け取る動的ルート。
import { Stack, useLocalSearchParams } from 'expo-router';
import { useCallback, useEffect, useState } from 'react';
import { ActivityIndicator, View } from 'react-native';

import { ErrorText } from '@/components/form';
import { NoteEditor } from '@/components/note-editor';
import { api, errorMessage, type Note } from '@/lib/api';

export default function EditNoteScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const [note, setNote] = useState<Note | null>(null);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    setNote(null);
    setError(null);
    try {
      setNote(await api.getNote(id)); // A07
    } catch (e) {
      setError(errorMessage(e));
    }
  }, [id]);

  useEffect(() => {
    void load();
  }, [load]);

  if (error) {
    return (
      <View style={{ padding: 16 }}>
        <Stack.Screen options={{ title: '付箋を編集' }} />
        <ErrorText message={error} />
      </View>
    );
  }
  if (!note) return <ActivityIndicator style={{ marginTop: 32 }} />;
  // key に version を渡し、再読込で最新の内容に入れ替える。
  return <NoteEditor key={note.version} note={note} onReload={load} />;
}
