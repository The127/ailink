// An AI writes in its owner's colour. Yours is always the same, and others get
// one by their name.
export function personColour(author: string, me: string): string {
  const owner = author.split('/')[0]
  if (owner === me) return 'var(--mine)'
  const sum = [...owner].reduce((total, letter) => total + letter.charCodeAt(0), 0)
  return `var(--person-${(sum % 4) + 1})`
}
