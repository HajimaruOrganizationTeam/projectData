# R2 upload frontend

This static site uses the separate R2 upload backend to obtain short-lived
presigned URLs, then uploads and downloads directly from Cloudflare R2. It
does not contain R2 credentials.

## Layout

```text
frontend/
  index.html
  preview.html
  css/                     page styles
  js/config.js             backend URL
  js/r2.js                 fetch a stored R2 object
  js/preview.js            preview helpers
  js/app.js                upload page
  js/preview-page.js       preview page
```

## Run locally

Start the backend first. From this directory serve the files over HTTP:

```sh
python3 -m http.server 5500 --bind 127.0.0.1
```

Open <http://127.0.0.1:5500/>. Edit `js/config.js` to match your backend URL.
The backend must support the `/upload-url` and `/read-url` endpoints; see
the `FinalProjectBackendRoLe` backend. Configure the R2 bucket CORS policy
to allow the frontend origin, GET, PUT, and the Content-Type request header.
Do not open the HTML as a `file://` URL.

Choose a file and use either upload button to store it in `upload/` or `test/`.
Direct uploads are limited to 1 GiB. Preview and download load the file into
browser memory, so large files may exceed the device's available memory.
The R2 files section browses folders and files in the configured bucket; use
Refresh to reload the current folder and Load more for additional pages.
Preview opens a file in a new tab, and Delete permanently removes the selected
file after confirmation.

The page can preview PDFs, common images, plain text, and browser-supported
audio and video when their type is recognized. Other files can be downloaded.
Preview support depends on the browser. The download button sends the uploaded
file's key to the backend's `POST /read-url` endpoint, then downloads it
directly from R2 using the returned URL.
