<script>
  import QRCode from 'qrcode'

  let { value = '' } = $props()
  let dataUrl = $state('')

  $effect(() => {
    const text = value
    if (!text) {
      dataUrl = ''
      return
    }
    let cancelled = false
    QRCode.toDataURL(text, { margin: 1, width: 288 })
      .then((url) => {
        if (!cancelled) dataUrl = url
      })
      .catch(() => {
        if (!cancelled) dataUrl = ''
      })
    return () => {
      cancelled = true
    }
  })
</script>

{#if dataUrl}
  <img
    src={dataUrl}
    alt="QR code de pareamento do WhatsApp"
    class="h-72 w-72 rounded-xl bg-white p-2"
  />
{/if}
