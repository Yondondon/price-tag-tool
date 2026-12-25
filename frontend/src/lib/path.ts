export function fileName(path: string): string {
  return path.split(/[\\/]/).pop() ?? path;
}

export function hasExtension(path: string, extension: string): boolean {
  return path.toLowerCase().endsWith(extension);
}
