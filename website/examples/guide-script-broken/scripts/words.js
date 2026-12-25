export function plural(count, word) {
  return count === 1 ? `1 ${word}` : `${count} ${word}s`;
}
