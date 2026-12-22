// Papéis de parede do chat. "none" mantém a cor normal do tema.
export const WALLPAPERS = [
  { id: 'mountain', label: 'Montanha', url: '/wallpapers/mountain.jpg' },
  { id: 'water', label: 'Água', url: '/wallpapers/water.jpg' },
  { id: 'forest', label: 'Mato', url: '/wallpapers/forest.jpg' },
  { id: 'dunes', label: 'Dunas', url: '/wallpapers/dunes.jpg' },
]

export const WALLPAPER_ORDER = ['none', ...WALLPAPERS.map((item) => item.id)]

export function wallpaperLabel(id) {
  if (id === 'none' || !id) return 'Cor normal'
  return WALLPAPERS.find((item) => item.id === id)?.label ?? 'Cor normal'
}

export function nextWallpaper(id) {
  const index = WALLPAPER_ORDER.indexOf(id)
  return WALLPAPER_ORDER[(index + 1) % WALLPAPER_ORDER.length]
}
