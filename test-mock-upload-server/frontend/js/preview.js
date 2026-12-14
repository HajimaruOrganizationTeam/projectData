const previewTypes = {
  'application/pdf': 'pdf',
  'text/plain': 'text',
  'image/png': 'image',
  'image/jpeg': 'image',
  'image/gif': 'image',
  'image/webp': 'image',
  'audio/mpeg': 'audio',
  'audio/ogg': 'audio',
  'audio/wave': 'audio',
  'audio/wav': 'audio',
  'audio/x-wav': 'audio',
  'video/mp4': 'video',
  'video/webm': 'video',
  'video/ogg': 'video',
};

function getPreviewType(contentType, key = '') {
  const type = (contentType || '').split(';', 1)[0].trim().toLowerCase();
  if (Object.hasOwn(previewTypes, type)) return type;
  if (type && type !== 'application/octet-stream') return '';
  const extensions = {
    pdf: 'application/pdf', txt: 'text/plain', log: 'text/plain',
    png: 'image/png', jpg: 'image/jpeg', jpeg: 'image/jpeg', gif: 'image/gif',
    webp: 'image/webp', mp3: 'audio/mpeg', wav: 'audio/wav',
    mp4: 'video/mp4', webm: 'video/webm',
  };
  const match = key.toLowerCase().match(/\.([a-z0-9]+)$/);
  return match && Object.hasOwn(extensions, match[1]) ? extensions[match[1]] : '';
}

async function createPreview(blob, type) {
  const kind = previewTypes[type];
  if (kind === 'text') {
    const element = document.createElement('pre');
    element.textContent = await blob.text();
    return { element, url: undefined };
  }
  const element = document.createElement(kind === 'pdf' ? 'iframe' :
    kind === 'image' ? 'img' : kind);
  if (kind === 'pdf') element.title = 'PDF preview';
  if (kind === 'image') element.alt = 'File preview';
  if (kind === 'audio' || kind === 'video') element.controls = true;
  const url = URL.createObjectURL(new Blob([blob], { type }));
  element.src = url;
  return { element, url };
}
