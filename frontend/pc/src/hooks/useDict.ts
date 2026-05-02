import { useState, useEffect, useCallback } from 'react';
import { dictApi } from '@/services/api';
import type { DictionaryItem } from '@/types';
import { useAuthStore } from '@/stores/authStore';

const cache = new Map<string, { items: DictionaryItem[]; expiry: number }>();
const CACHE_TTL = 300_000; // 5 minutes

/**
 * useDict - fetches and caches dictionary items by dict_code.
 * Provides display mapping helpers for status names, colors, etc.
 */
export function useDict(dictCode: string | null) {
  const { user } = useAuthStore();
  const tenantId = user?.tenantId ?? 1;
  const [items, setItems] = useState<DictionaryItem[]>([]);
  const [loading, setLoading] = useState(false);

  const fetchItems = useCallback(async () => {
    if (!dictCode) return;
    const cached = cache.get(dictCode);
    if (cached && cached.expiry > Date.now()) {
      setItems(cached.items);
      return;
    }
    setLoading(true);
    try {
      const result = await dictApi.listItems({ tenant_id: tenantId, dict_code: dictCode });
      const data = (result as any)?.data ?? [];
      cache.set(dictCode, { items: data, expiry: Date.now() + CACHE_TTL });
      setItems(data);
    } catch {
      // Silent fail - keep stale cache or empty
    } finally {
      setLoading(false);
    }
  }, [dictCode, tenantId]);

  useEffect(() => {
    fetchItems();
  }, [fetchItems]);

  const getItemName = (code: string): string =>
    items.find((i) => i.item_code === code)?.item_name ?? code;

  const getItemValue = (code: string): string =>
    items.find((i) => i.item_code === code)?.item_value ?? code;

  const options = items
    .filter((i) => i.status === 1)
    .map((i) => ({ value: i.item_code, label: i.item_name }));

  return { items, loading, getItemName, getItemValue, options, refresh: fetchItems };
}
