export const itemIdPattern = /^[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i;

export function workspacePath(value: unknown): string {
  if (value === '/library' || value === '/inbox' || value === '/operations' || value === '/vocabulary') return value;
  if (typeof value === 'string' && value.startsWith('/items/') && itemIdPattern.test(value.slice(7))) {
    return value;
  }
  return '/library';
}
