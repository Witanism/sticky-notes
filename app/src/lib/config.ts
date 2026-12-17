import Constants from 'expo-constants';
import { Platform } from 'react-native';

/**
 * APIのURLを決める。
 * 1. 環境変数 EXPO_PUBLIC_API_URL があればそれを使う（本番ビルドはこれで指定する）
 * 2. Web で未設定なら http://localhost:8080
 * 3. 実機（Expo Go）で未設定なら、Expo を起動したPCのIPアドレスの 8080 番
 *    （実機から見た localhost はスマホ自身なので、PCのIPが必要）
 */
function resolveApiUrl(): string {
  const fromEnv = process.env.EXPO_PUBLIC_API_URL;
  if (fromEnv) return fromEnv.replace(/\/$/, '');
  if (Platform.OS === 'web') return 'http://localhost:8080';
  const host = Constants.expoConfig?.hostUri?.split(':')[0];
  return `http://${host ?? 'localhost'}:8080`;
}

export const API_URL = resolveApiUrl();
