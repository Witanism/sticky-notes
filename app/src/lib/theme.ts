import type { Color } from './api';

/** 付箋の色（設計書：黄・桃・青・緑・紫の5色、初期値は黄）。 */
export const noteColors: Record<Color, { bg: string; label: string }> = {
  yellow: { bg: '#FFF3A3', label: '黄' },
  pink: { bg: '#FFD1DC', label: '桃' },
  blue: { bg: '#CDE7FF', label: '青' },
  green: { bg: '#D4F5C9', label: '緑' },
  purple: { bg: '#E5D4FF', label: '紫' },
};

export const colorKeys = Object.keys(noteColors) as Color[];

export const ui = {
  primary: '#2563EB',
  danger: '#DC2626',
  text: '#111827',
  muted: '#6B7280',
  border: '#D1D5DB',
  background: '#F9FAFB',
};
