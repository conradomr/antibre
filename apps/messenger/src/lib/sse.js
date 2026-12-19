// Assina o stream de pareamento do server (SSE); devolve a função que fecha.
export function subscribeQR(onEvent) {
  const source = new EventSource('/api/whatsapp/qr')
  source.onmessage = (message) => {
    try {
      onEvent(JSON.parse(message.data))
    } catch {
      // evento malformado: ignora
    }
  }
  return () => source.close()
}
