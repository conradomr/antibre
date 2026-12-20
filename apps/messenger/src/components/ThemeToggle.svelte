<script>
  let { class: className = '' } = $props()

  // index.html já aplicou o tema salvo antes de renderizar.
  let dark = $state(document.documentElement.classList.contains('dark'))

  function toggle() {
    dark = !dark
    const root = document.documentElement
    // aplica sem transição (senão a página inteira anima a troca de cores)
    root.classList.add('theme-switching')
    root.classList.toggle('dark', dark)
    void root.offsetHeight // força o recálculo de estilo antes de liberar
    requestAnimationFrame(() => {
      requestAnimationFrame(() => root.classList.remove('theme-switching'))
    })
    try {
      localStorage.setItem('antibre-theme', dark ? 'dark' : 'light')
    } catch {}
  }
</script>

<button
  type="button"
  onclick={toggle}
  aria-label={dark ? 'Mudar para tema claro' : 'Mudar para tema escuro'}
  title={dark ? 'Tema claro' : 'Tema escuro'}
  class="flex h-8 w-8 items-center justify-center rounded-lg border border-line text-ink/70 transition hover:bg-hover hover:text-ink {className}"
>
  {#if dark}
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="h-4 w-4">
      <circle cx="12" cy="12" r="4" />
      <path
        d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"
      />
    </svg>
  {:else}
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="h-4 w-4">
      <path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z" />
    </svg>
  {/if}
</button>
