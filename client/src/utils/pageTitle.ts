export function setPageTitle(title: string) {
  const label = title.trim()
  document.title = label ? `${label} · GoFilm` : 'GoFilm'
}
