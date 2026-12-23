// JSON values in browser storage, which the browser can disable or fill up.
export function read<T>(storage: () => Storage, key: string, fallback: T): T {
  try {
    return JSON.parse(storage().getItem(key) ?? 'null') ?? fallback
  } catch {
    return fallback
  }
}

export function write(storage: () => Storage, key: string, value: unknown): boolean {
  try {
    storage().setItem(key, JSON.stringify(value))
    return true
  } catch {
    return false
  }
}
