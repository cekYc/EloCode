const NAMES: Record<string, string> = {
  go: 'Go',
  rust: 'Rust',
  python: 'Python',
  javascript: 'JavaScript',
  typescript: 'TypeScript',
  c: 'C',
  'c++': 'C++',
  java: 'Java',
};

export const LANGUAGES = Object.keys(NAMES);

export function languageName(id: string): string {
  return NAMES[id] ?? id.charAt(0).toUpperCase() + id.slice(1);
}
