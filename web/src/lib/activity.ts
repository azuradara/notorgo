export const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone;
export const periods = { 1: "24 hours", 7: "7 days", 30: "30 days", 90: "90 days" };

export const periodStart = (days: string) => Date.now() - Number(days) * 24 * 60 * 60 * 1000;

export function barHours(days: number) {
  if (days === 1) {
    return 1;
  }

  return days === 7 ? 3 : 24;
}

export function groupHours<T extends { at: string }>(
  rows: T[],
  hours: number,
  add: (total: T, row: T) => T,
) {
  if (hours === 1 || hours === 24) {
    return rows;
  }

  const groups = new Map<string, T>();
  for (const row of rows) {
    const at = new Date(row.at);
    const key = `${at.toDateString()} ${Math.floor(at.getHours() / hours)}`;
    const total = groups.get(key);
    groups.set(key, total ? add(total, row) : row);
  }

  return [...groups.values()];
}

export function addCounts(total: Record<string, number>, counts: Record<string, number>) {
  const sum = { ...total };
  for (const [name, count] of Object.entries(counts)) {
    sum[name] = (sum[name] ?? 0) + count;
  }

  return sum;
}

export function addRows<T extends { at: string }>(total: T, row: T) {
  const { at, ...counts } = total;
  const sums = Object.entries(counts).map(([name, count]) => [
    name,
    Number(count) + Number(row[name as keyof T]),
  ]);
  return { at, ...Object.fromEntries(sums) } as T;
}
