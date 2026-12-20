<script>
  let { name = '', chat = null, size = 'md' } = $props()

  const palette = [
    '#475b96', // azul da marca
    '#8a5a44', // terracota
    '#5f7a5b', // musgo
    '#8a7a3f', // oliva
    '#6b4f7a', // ameixa
    '#3f6f7a', // petróleo
  ]

  const sizes = {
    sm: 'h-8 w-8 text-[11px]',
    md: 'h-10 w-10 text-xs',
    lg: 'h-12 w-12 text-sm',
  }

  let failed = $state(false)

  // Ao trocar de chat, tenta a imagem de novo.
  $effect(() => {
    chat?.id
    failed = false
  })

  const initials = $derived(
    name
      .trim()
      .split(/\s+/)
      .slice(0, 2)
      .map((word) => word[0]?.toUpperCase() ?? '')
      .join('') || '?',
  )

  const color = $derived.by(() => {
    let hash = 0
    for (const char of name) hash = (hash * 31 + char.codePointAt(0)) >>> 0
    return palette[hash % palette.length]
  })

  const imageURL = $derived(chat ? `/api/avatar?chat=${encodeURIComponent(chat.id)}` : '')
  const showImage = $derived(Boolean(chat?.avatar) && !failed && imageURL !== '')
</script>

{#if showImage}
  <img
    src={imageURL}
    alt=""
    class="{sizes[size] ?? sizes.md} shrink-0 rounded-full object-cover"
    onerror={() => (failed = true)}
  />
{:else}
  <span
    class="flex shrink-0 items-center justify-center rounded-full font-semibold text-white {sizes[
      size
    ] ?? sizes.md}"
    style="background: {color}"
    title={name}
  >
    {initials}
  </span>
{/if}
