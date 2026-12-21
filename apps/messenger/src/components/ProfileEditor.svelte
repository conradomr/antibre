<script>
  import { saveProfile } from '../lib/api.js'
  import Avatar from './Avatar.svelte'

  let { profile, onClose, onSaved } = $props()

  let name = $state(profile.name)
  let nickname = $state(profile.nickname)
  let photo = $state('') // nova foto (data URL)
  let removePhoto = $state(false)
  let error = $state('')
  let busy = $state(false)

  const preview = $derived(
    photo || (!removePhoto && profile.hasAvatar ? '/api/profile/avatar' : ''),
  )

  async function pickPhoto(event) {
    const file = event.currentTarget.files?.[0]
    if (!file) return
    try {
      photo = await resizeToDataURL(file, 256)
      removePhoto = false
    } catch {
      error = 'Não foi possível ler a imagem.'
    }
    event.currentTarget.value = ''
  }

  // Redimensiona no navegador para mandar uma foto pequena ao server.
  function resizeToDataURL(file, max) {
    return new Promise((resolve, reject) => {
      const image = new Image()
      const url = URL.createObjectURL(file)
      image.onload = () => {
        const scale = Math.min(1, max / Math.max(image.width, image.height))
        const canvas = document.createElement('canvas')
        canvas.width = Math.round(image.width * scale)
        canvas.height = Math.round(image.height * scale)
        canvas.getContext('2d').drawImage(image, 0, 0, canvas.width, canvas.height)
        URL.revokeObjectURL(url)
        resolve(canvas.toDataURL('image/jpeg', 0.85))
      }
      image.onerror = () => {
        URL.revokeObjectURL(url)
        reject(new Error('imagem inválida'))
      }
      image.src = url
    })
  }

  async function save() {
    if (busy) return
    const trimmed = name.trim()
    if (!trimmed) {
      error = 'O nome é obrigatório.'
      return
    }
    busy = true
    error = ''
    try {
      const updated = await saveProfile({
        name: trimmed,
        nickname: nickname.trim(),
        photo,
        removePhoto,
      })
      onSaved(updated)
    } catch (err) {
      error = err.message
    } finally {
      busy = false
    }
  }
</script>

<div
  class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
  onclick={onClose}
  role="presentation"
>
  <div
    class="w-full max-w-sm rounded-2xl border border-line bg-panel p-5 shadow-lg"
    role="dialog"
    aria-label="Editar meus dados"
    onclick={(event) => event.stopPropagation()}
  >
    <h2 class="mb-4 font-display text-2xl">Meus dados</h2>

    <div class="mb-4 flex items-center gap-3">
      {#if preview}
        <img src={preview} alt="" class="h-12 w-12 rounded-full object-cover" />
      {:else}
        <Avatar name={name || profile.name} size="lg" />
      {/if}
      <div class="flex flex-col gap-1">
        <label
          class="cursor-pointer rounded-lg border border-line px-3 py-1.5 text-xs text-ink/80 transition hover:bg-hover"
        >
          Trocar foto
          <input type="file" accept="image/*" class="hidden" onchange={pickPhoto} />
        </label>
        {#if preview}
          <button
            onclick={() => {
              photo = ''
              removePhoto = true
            }}
            class="text-left text-[11px] text-muted underline underline-offset-2 transition hover:text-ink"
          >
            Remover foto
          </button>
        {/if}
      </div>
    </div>

    <div class="space-y-3">
      <label class="block space-y-1 text-sm">
        <span class="text-ink/80">Nome *</span>
        <input
          bind:value={name}
          maxlength="40"
          class="w-full rounded-lg border border-line bg-field px-3 py-2 text-sm outline-none transition focus:border-brand"
        />
      </label>
      <label class="block space-y-1 text-sm">
        <span class="text-ink/80">Apelido</span>
        <input
          bind:value={nickname}
          maxlength="32"
          placeholder="opcional"
          class="w-full rounded-lg border border-line bg-field px-3 py-2 text-sm outline-none transition placeholder:text-muted focus:border-brand"
        />
      </label>
    </div>

    {#if error}
      <p class="mt-3 text-xs text-danger">{error}</p>
    {/if}

    <div class="mt-4 flex justify-end gap-2">
      <button
        onclick={onClose}
        class="rounded-lg border border-line px-3 py-1.5 text-xs transition hover:bg-hover"
      >
        Cancelar
      </button>
      <button
        onclick={save}
        disabled={busy}
        class="rounded-lg bg-brand px-3 py-1.5 text-xs font-medium text-white transition hover:bg-brand-strong disabled:opacity-50"
      >
        Salvar
      </button>
    </div>
  </div>
</div>
