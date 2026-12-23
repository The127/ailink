// Your colour is always the same, and others get one by their name.
export function personColour(person: string, me: string): string {
  if (person === me) return 'var(--mine)'
  const sum = [...person].reduce((total, letter) => total + letter.charCodeAt(0), 0)
  return `var(--person-${(sum % 4) + 1})`
}
