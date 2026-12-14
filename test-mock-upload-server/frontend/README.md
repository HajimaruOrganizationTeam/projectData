# R2 upload frontend

This static site uses the separate R2 upload backend. It does not contain R2
credentials and does not upload directly to Cloudflare.

## Run locally

Start the backend first. From this directory serve the files over HTTP:

```sh
python3 -m http.server 5500 --bind 127.0.0.1
```

Open <http://127.0.0.1:5500/>. The default backend URL in `config.js` is
`http://127.0.0.1:8081`. Edit it to match your backend's public URL when
deploying. Set the backend's `FRONTEND_ORIGIN` to this site's exact origin.
Do not open the HTML as a `file://` URL.

Choose a file and use either upload button to store it in `upload/` or `test/`.
The R2 files section browses folders and files in the configured bucket; use
Refresh to reload the current folder and Load more for additional pages.
Preview opens a file in a new tab, and Delete permanently removes the selected
file after confirmation.

The page can preview PDFs, common images, plain text, and browser-supported
audio and video when their type is recognized. Other files can be downloaded.
Preview support depends on the browser. The download button sends the uploaded
file's key to the backend's `POST /download` endpoint, which retrieves it from
R2 and returns it to the browser.
