export type Service = { id: number; name: string; url: string; personal: boolean }
export type Preferences = { color: string; categories: string[]; assignments: Record<number, string> }
export type Session = {
  user: { username: string }
  services?: Service[]
  expires_at: string
  preferences?: Preferences
}

export const defaults: Preferences = { color: '#11665f', categories: [], assignments: {} }
export const unassigned = '未分类'

export function groups(services: Service[], prefs: Preferences) {
  const result = new Map([...prefs.categories, unassigned].map(name => [name, [] as Service[]]))
  for (const service of services) {
    const category = result.get(prefs.assignments[service.id]) ?? result.get(unassigned)!
    category.push(service)
  }
  return Array.from(result).filter(([, items]) => items.length)
}

// Preserve hue while keeping white button labels and navigation legible.
export function readableColor(hex: string) {
  const rgb = [1, 3, 5].map(i => parseInt(hex.slice(i, i + 2), 16))
  function linear(n: number) {
    const v = n / 255
    return v <= .04045 ? v / 12.92 : ((v + .055) / 1.055) ** 2.4
  }
  while (linear(rgb[0]) * .2126 + linear(rgb[1]) * .7152 + linear(rgb[2]) * .0722 > .18) {
    rgb.forEach((v, i) => { rgb[i] = Math.floor(v * .95) })
  }
  return '#' + rgb.map(n => n.toString(16).padStart(2, '0')).join('')
}
