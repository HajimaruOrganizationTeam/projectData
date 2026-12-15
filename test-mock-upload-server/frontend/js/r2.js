async function fetchStoredObject(key) {
  const signedResponse = await fetch(new URL('/read-url', window.API_BASE_URL), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ key }),
  });
  if (!signedResponse.ok) throw new Error(`Could not prepare download (HTTP ${signedResponse.status}).`);
  const { url } = await signedResponse.json();
  const response = await fetch(url);
  if (!response.ok) throw new Error(`Could not download file (HTTP ${response.status}).`);
  return response;
}
