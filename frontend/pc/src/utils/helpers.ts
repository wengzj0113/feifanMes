import dayjs from 'dayjs';

export function formatDateTime(date?: string | null): string {
  if (!date) return '-';
  return dayjs(date).format('YYYY-MM-DD HH:mm');
}

export function formatDate(date?: string | null): string {
  if (!date) return '-';
  return dayjs(date).format('YYYY-MM-DD');
}

export function getPriorityColor(priority: number): string {
  // UI规范V1.0: 1-3灰, 4-6蓝(#1A73E8), 7-8橙(#FF9800), 9-10红(#EA4335) + 紧急动画
  if (priority >= 9) return '#EA4335'; // 特急/最高 - red with flash animation in UI
  if (priority >= 7) return '#FF9800'; // 较高/紧急 - orange
  if (priority >= 4) return '#1A73E8'; // 中等 - industrial blue
  return '#9E9E9E'; // 低优先级 - gray
}

export function getPriorityLevel(priority: number): string {
  if (priority >= 9) return '最高';
  if (priority >= 7) return '紧急';
  if (priority >= 4) return '中等';
  return '普通';
}

export function getTimeRemaining(endTime?: string | null): string {
  if (!endTime) return '-';
  const diff = dayjs(endTime).diff(dayjs(), 'hour');
  if (diff < 0) return `已超时 ${Math.abs(diff)}h`;
  if (diff < 24) return `剩余 ${diff}h`;
  return `剩余 ${Math.floor(diff / 24)} 天`;
}

export function isOverdue(endTime?: string | null): boolean {
  if (!endTime) return false;
  return dayjs().isAfter(dayjs(endTime));
}

export function getPageFromParams(search: string): number {
  const params = new URLSearchParams(search);
  return Number(params.get('page')) || 1;
}

export function getPageSizeFromParams(search: string): number {
  const params = new URLSearchParams(search);
  return Number(params.get('pageSize')) || 20;
}
