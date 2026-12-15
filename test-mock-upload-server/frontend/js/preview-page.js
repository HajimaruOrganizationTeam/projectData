async function loadPreview() {
  const status = document.querySelector('#status');
  const key = new URLSearchParams(window.location.search).get('key');
  if (!key) {
    status.className = 'error';
    status.textContent = 'No file key was provided.';
    return;
  }
  document.querySelector('#filename').textContent = key;
  try {
    const response = await fetchStoredObject(key);
    const type = getPreviewType(response.headers.get('Content-Type'), key);
    if (!type) {
      if (response.body) await response.body.cancel();
      status.textContent = 'Preview is not available for this file type.';
      return;
    }
    const { element, url } = await createPreview(await response.blob(), type);
    document.querySelector('#preview').append(element);
    if (url) window.addEventListener('pagehide', (event) => {
      if (!event.persisted) URL.revokeObjectURL(url);
    });
    status.textContent = '';
  } catch (error) {
    status.className = 'error';
    status.textContent = error instanceof Error ? error.message : 'Could not load preview.';
  }
}
loadPreview();
