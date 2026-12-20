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
    <!-- olho fechado (noite) -->
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="h-4 w-4">
      <path d="M4 12c2.5 2.8 5.2 4.2 8 4.2s5.5-1.4 8-4.2" stroke-linecap="round" />
      <path d="M8 15.5l-1 2M12 16.2v2.2M16 15.5l1 2" stroke-linecap="round" />
    </svg>
  {:else}
    <!-- olho aberto (dia) -->
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="h-4 w-4">
      <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7z" stroke-linejoin="round" />
      <circle cx="12" cy="12" r="3" />
    </svg>
  {/if}
</button>
