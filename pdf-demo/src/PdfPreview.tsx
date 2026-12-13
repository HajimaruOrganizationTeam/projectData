"use client";

import { useState } from "react";

const pdfUrl =
  "https://pub-a5e38a58871f4e239ef46ca380103fdd.r2.dev/test/%E0%B8%A3%E0%B8%B2%E0%B8%A2%E0%B8%87%E0%B8%B2%E0%B8%99%E0%B8%81%E0%B8%B2%E0%B8%A3%E0%B8%9B%E0%B8%8F%E0%B8%B4%E0%B8%9A%E0%B8%B1%E0%B8%95%E0%B8%B4%E0%B8%87%E0%B8%B2%E0%B8%99%E0%B8%AA%E0%B8%AB%E0%B8%81%E0%B8%B4%E0%B8%88%E0%B8%A8%E0%B8%B6%E0%B8%81%E0%B8%A9%E0%B8%B2%20%E0%B8%9A%E0%B8%A3%E0%B8%B4%E0%B8%A9%E0%B8%B1%E0%B8%97%20%E0%B8%97%E0%B8%AB%E0%B8%B2%E0%B8%A3%E0%B9%84%E0%B8%97%E0%B8%A2%E0%B8%98%E0%B8%99%E0%B8%8A%E0%B8%B2%E0%B8%95%20%E0%B8%88%E0%B8%B3%E0%B8%81%E0%B8%B1%E0%B8%94%20(%E0%B8%A1%E0%B8%AB%E0%B8%B2%E0%B8%8A%E0%B8%99)%20-%20660170075%20%E0%B8%8A%E0%B8%A5%E0%B8%98%E0%B8%B5%20%E0%B9%80%E0%B8%81%E0%B8%B4%E0%B8%94%E0%B8%81%E0%B9%88%E0%B8%AD%E0%B8%A7%E0%B8%87%E0%B8%A8%E0%B9%8C.pdf";

export default function PdfPreview() {
  const [showPdf, setShowPdf] = useState(false);

  return (
    <div>
      <button type="button" onClick={() => setShowPdf((visible) => !visible)}>
        {showPdf ? "Hide PDF" : "Preview PDF"}
      </button>

      {showPdf && (
        <iframe src={pdfUrl} title="PDF preview" width="100%" height="600" />
      )}
    </div>
  );
}
