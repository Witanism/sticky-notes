// S03 付箋一覧（/）
import { router, Stack, useFocusEffect } from 'expo-router';
import { useCallback, useEffect, useState } from 'react';
import { AppState, FlatList, Platform, Pressable, RefreshControl, StyleSheet, Text, View } from 'react-native';

import { Button, ErrorText } from '@/components/form';
import { api, errorMessage, type Note } from '@/lib/api';
import { useAuth } from '@/lib/auth';
import { noteColors, ui } from '@/lib/theme';

export default function NotesScreen() {
  const { signOut } = useAuth();
  const [notes, setNotes] = useState<Note[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [refreshing, setRefreshing] = useState(false);

  const load = useCallback(async () => {
    try {
      setNotes(await api.listNotes());
      setError(null);
    } catch (e) {
      setError(errorMessage(e));
    }
  }, []);

  // F6 端末間同期：画面が表示されるたびに A05 を呼ぶ（設計書 1章）。
  useFocusEffect(
    useCallback(() => {
      void load();
    }, [load]),
  );

  // アプリが前面に戻ったときも再取得する。
  useEffect(() => {
    const sub = AppState.addEventListener('change', (s) => {
      if (s === 'active') void load();
    });
    return () => sub.remove();
  }, [load]);

  const refresh = async () => {
    setRefreshing(true);
    await load();
    setRefreshing(false);
  };

  return (
    <View style={styles.root}>
      <Stack.Screen
        options={{
          title: '付箋',
          headerRight: () => (
            <Pressable onPress={() => void signOut()} hitSlop={8}>
              <Text style={styles.headerLink}>ログアウト</Text>
            </Pressable>
          ),
        }}
      />
      <ErrorText message={error} />
      <FlatList
        data={notes ?? []}
        keyExtractor={(n) => n.id}
        numColumns={2}
        columnWrapperStyle={styles.row}
        contentContainerStyle={styles.list}
        refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
        ListHeaderComponent={
          // Web には「引っ張って再読込」がないため、ボタンを出す。
          Platform.OS === 'web' ? <Button title="再読込" onPress={refresh} variant="plain" /> : undefined
        }
        ListEmptyComponent={
          notes ? <Text style={styles.empty}>付箋はまだありません。「＋」から作成できます。</Text> : undefined
        }
        renderItem={({ item }) => (
          <Pressable
            onPress={() => router.push(`/notes/${item.id}`)}
            style={({ pressed }) => [styles.card, { backgroundColor: noteColors[item.color].bg }, pressed && { opacity: 0.7 }]}>
            <Text style={styles.cardBody} numberOfLines={6}>
              {item.body}
            </Text>
            <Text style={styles.cardDate}>{new Date(item.updatedAt).toLocaleString('ja-JP')}</Text>
          </Pressable>
        )}
      />
      <Pressable
        accessibilityRole="button"
        accessibilityLabel="新しい付箋"
        onPress={() => router.push('/notes/new')}
        style={({ pressed }) => [styles.fab, pressed && { opacity: 0.8 }]}>
        <Text style={styles.fabText}>＋</Text>
      </Pressable>
    </View>
  );
}

const styles = StyleSheet.create({
  root: { flex: 1, backgroundColor: ui.background },
  headerLink: { color: ui.primary, fontSize: 16, paddingHorizontal: 8 },
  list: { padding: 12, gap: 12, width: '100%', maxWidth: 900, alignSelf: 'center', paddingBottom: 96 },
  row: { gap: 12 },
  card: { flex: 1, minHeight: 120, borderRadius: 8, padding: 12, justifyContent: 'space-between', maxWidth: '50%' },
  cardBody: { fontSize: 16, color: ui.text, lineHeight: 22 },
  cardDate: { fontSize: 11, color: ui.muted, marginTop: 8 },
  empty: { textAlign: 'center', color: ui.muted, marginTop: 48 },
  fab: {
    position: 'absolute',
    right: 24,
    bottom: 32,
    width: 60,
    height: 60,
    borderRadius: 30,
    backgroundColor: ui.primary,
    alignItems: 'center',
    justifyContent: 'center',
    elevation: 4,
    shadowColor: '#000',
    shadowOpacity: 0.2,
    shadowRadius: 4,
    shadowOffset: { width: 0, height: 2 },
  },
  fabText: { color: '#fff', fontSize: 30, lineHeight: 32 },
});
