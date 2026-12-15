const apiBase = new URL(window.API_BASE_URL);
const form = document.querySelector('#upload-form');
const input = document.querySelector('#file');
const uploadButtons = form.querySelectorAll('button[type="submit"]');
const status = document.querySelector('#status');
const result = document.querySelector('#result');
const preview = document.querySelector('#preview');
const download = document.querySelector('#download');
const folders = document.querySelector('#folders');
const files = document.querySelector('#files');
const listStatus = document.querySelector('#list-status');
const currentFolder = document.querySelector('#current-folder');
const parentFolder = document.querySelector('#parent-folder');
const loadMore = document.querySelector('#load-more');
let prefix = '';
let continuationToken = '';
let listRequest = 0;
let previewUrl;
let uploadedFile;

async function listObjects(append = false) {
  const request = ++listRequest;
  const requestPrefix = prefix;
  const url = new URL('/objects', apiBase);
  url.searchParams.set('prefix', requestPrefix);
  if (append) url.searchParams.set('continuationToken', continuationToken);
  listStatus.className = '';
  listStatus.textContent = 'Loading files…';
  loadMore.disabled = true;
  if (!append) {
    continuationToken = '';
    loadMore.hidden = true;
    folders.replaceChildren();
    files.replaceChildren();
  }
  currentFolder.textContent = requestPrefix || '/';
  parentFolder.hidden = !requestPrefix;
  try {
    const response = await fetch(url);
    if (!response.ok) throw new Error(`Could not list files (HTTP ${response.status}).`);
    const page = await response.json();
    if (request !== listRequest) return;
    for (const folder of page.folders) {
      const item = document.createElement('li');
      const open = document.createElement('button');
      open.type = 'button';
      open.className = 'folder-button';
      open.textContent = folder.slice(requestPrefix.length) || folder;
      open.addEventListener('click', () => {
        prefix = folder;
        listObjects();
      });
      item.append(open);
      folders.append(item);
    }
    for (const key of page.files) {
      const item = document.createElement('li');
      const name = document.createElement('span');
      name.className = 'file-name';
      name.textContent = key.slice(requestPrefix.length) || key;
      const previewLink = document.createElement('a');
      const previewPage = new URL('preview.html', window.location.href);
      previewPage.searchParams.set('key', key);
      previewLink.href = previewPage.href;
      previewLink.target = '_blank';
      previewLink.rel = 'noopener noreferrer';
      previewLink.className = 'button';
      previewLink.textContent = 'Preview';
      const remove = document.createElement('button');
      remove.type = 'button';
      remove.className = 'delete-button';
      remove.textContent = 'Delete';
      remove.addEventListener('click', async () => {
        if (!window.confirm(`Permanently delete "${key}" from R2?`)) return;
        remove.disabled = true;
        listStatus.className = '';
        listStatus.textContent = 'Deleting file…';
        try {
          const response = await fetch(new URL('/delete', apiBase), {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ key }),
          });
          if (!response.ok) throw new Error(`Could not delete file (HTTP ${response.status}).`);
          await listObjects();
        } catch (error) {
          listStatus.className = 'error';
          listStatus.textContent = error instanceof Error ? error.message : 'Could not delete file.';
          remove.disabled = false;
        }
      });
      item.append(name, previewLink, remove);
      files.append(item);
    }
    continuationToken = page.continuationToken;
    loadMore.hidden = !continuationToken;
    listStatus.textContent = folders.childElementCount || files.childElementCount ? '' : 'This folder is empty.';
  } catch (error) {
    if (request !== listRequest) return;
    listStatus.className = 'error';
    listStatus.textContent = error instanceof Error ? error.message : 'Could not list files.';
  } finally {
    if (request === listRequest) loadMore.disabled = false;
  }
}

document.querySelector('#refresh-files').addEventListener('click', () => listObjects());
parentFolder.addEventListener('click', () => {
  prefix = prefix.slice(0, -1);
  prefix = prefix.slice(0, prefix.lastIndexOf('/') + 1);
  listObjects();
});
loadMore.addEventListener('click', () => listObjects(true));
listObjects();

download.addEventListener('click', async () => {
  if (!uploadedFile) return;
  const { key, name } = uploadedFile;
  download.disabled = true;
  status.className = '';
  status.textContent = 'Downloading from Cloudflare R2…';
  try {
    const response = await fetchStoredObject(key);
    const url = URL.createObjectURL(await response.blob());
    const link = document.createElement('a');
    link.href = url;
    link.download = name;
    document.body.append(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 60000);
    status.textContent = 'Download started.';
  } catch (error) {
    status.className = 'error';
    status.textContent = error instanceof Error ? error.message : 'Download failed.';
  } finally {
    download.disabled = false;
  }
});

form.addEventListener('submit', async (event) => {
  event.preventDefault();
  const file = input.files[0];
  if (!file) return;
  if (file.size === 0 || file.size > 1024 * 1024 * 1024) {
    status.className = 'error';
    status.textContent = 'Choose a non-empty file no larger than 1 GiB.';
    return;
  }

  const folder = event.submitter?.value;
  if (folder !== 'upload' && folder !== 'test') {
    status.className = 'error';
    status.textContent = 'Choose an upload destination.';
    return;
  }
  uploadButtons.forEach((button) => { button.disabled = true; });
  status.className = '';
  status.textContent = 'Uploading…';
  result.hidden = true;
  uploadedFile = undefined;
  preview.replaceChildren();
  if (previewUrl) URL.revokeObjectURL(previewUrl);
  previewUrl = undefined;

  try {
    const header = new Uint8Array(await file.slice(0, 512).arrayBuffer());
    const response = await fetch(new URL('/upload-url', apiBase), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ folder, size: file.size, header: btoa(String.fromCharCode(...header)) }),
    });
    const uploaded = await response.json();
    if (!response.ok) throw new Error(uploaded.error || 'Could not prepare upload.');
    const upload = await fetch(uploaded.uploadUrl, {
      method: 'PUT',
      headers: { 'Content-Type': uploaded.contentType },
      body: file,
    });
    if (!upload.ok) throw new Error(`Upload failed (HTTP ${upload.status}).`);

    document.querySelector('#filename').textContent = file.name;
    uploadedFile = { key: uploaded.key, name: file.name };
    result.hidden = false;
    status.textContent = 'Uploaded to Cloudflare R2.';
    listObjects();

    const type = uploaded.contentType.split(';', 1)[0].toLowerCase();
    const images = ['image/png', 'image/jpeg', 'image/gif', 'image/webp'];
    const audio = ['audio/mpeg', 'audio/ogg', 'audio/wave', 'audio/wav', 'audio/x-wav'];
    const video = ['video/mp4', 'video/webm', 'video/ogg'];
    if (type !== 'application/pdf' && type !== 'text/plain' &&
        !images.includes(type) && !audio.includes(type) && !video.includes(type)) {
      preview.textContent = 'Preview is not available for this file type. You can download it instead.';
      return;
    }

    status.textContent = 'Uploaded. Loading preview from R2…';
    const stored = await fetchStoredObject(uploaded.key);
    const blob = new Blob([await stored.blob()], { type });
    if (type === 'text/plain') {
      const pre = document.createElement('pre');
      pre.textContent = await blob.text();
      preview.append(pre);
    } else {
      previewUrl = URL.createObjectURL(blob);
      const element = document.createElement(type === 'application/pdf' ? 'iframe' :
        images.includes(type) ? 'img' : audio.includes(type) ? 'audio' : 'video');
      if (element instanceof HTMLIFrameElement) {
        element.title = 'PDF preview';
      }
      if (element instanceof HTMLImageElement) element.alt = 'Uploaded file preview';
      if (element instanceof HTMLMediaElement) element.controls = true;
      element.src = previewUrl;
      preview.append(element);
    }
    status.textContent = 'Uploaded to Cloudflare R2.';
  } catch (error) {
    status.className = 'error';
    status.textContent = error instanceof Error ? error.message : 'Something went wrong.';
  } finally {
    uploadButtons.forEach((button) => { button.disabled = false; });
  }
});
