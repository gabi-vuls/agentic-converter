import type {
  ConvertItem,
  ConvFile,
  FormatsResponse,
  ResultsResponse,
  UploadResponse,
} from "../types";

const API = "/api";

async function asError(res: Response): Promise<string> {
  try {
    const body = await res.json();
    if (body?.error) return body.error as string;
  } catch {
    /* fall through */
  }
  return `Request failed (${res.status})`;
}

export async function getFormats(): Promise<FormatsResponse> {
  const res = await fetch(`${API}/formats`);
  if (!res.ok) throw new Error(await asError(res));
  return res.json();
}

/** Uploads files with progress reporting via XHR. */
export function uploadFiles(
  files: File[],
  onProgress?: (pct: number) => void,
): Promise<UploadResponse> {
  return new Promise((resolve, reject) => {
    const form = new FormData();
    for (const f of files) form.append("files", f, f.name);

    const xhr = new XMLHttpRequest();
    xhr.open("POST", `${API}/upload`);
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable && onProgress) {
        onProgress(Math.round((e.loaded / e.total) * 100));
      }
    };
    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) {
        resolve(JSON.parse(xhr.responseText));
      } else {
        try {
          reject(new Error(JSON.parse(xhr.responseText).error));
        } catch {
          reject(new Error(`Upload failed (${xhr.status})`));
        }
      }
    };
    xhr.onerror = () => reject(new Error("Network error during upload"));
    xhr.send(form);
  });
}

export async function convert(
  jobId: string,
  items: ConvertItem[],
): Promise<{ jobId: string; files: ConvFile[] }> {
  const res = await fetch(`${API}/jobs/${jobId}/convert`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ items }),
  });
  if (!res.ok) throw new Error(await asError(res));
  return res.json();
}

export async function imagesToPdf(
  jobId: string,
  order: string[],
  opts: { quality: number; maxDimension: number; stripMetadata: boolean },
): Promise<ResultsResponse> {
  const res = await fetch(`${API}/jobs/${jobId}/images-to-pdf`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ order, ...opts }),
  });
  if (!res.ok) throw new Error(await asError(res));
  return res.json();
}

export async function pdfToImages(
  jobId: string,
  body: {
    format: string;
    dpi: number;
    quality: number;
    maxDimension: number;
    stripMetadata: boolean;
  },
): Promise<ResultsResponse> {
  const res = await fetch(`${API}/jobs/${jobId}/pdf-to-images`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (!res.ok) throw new Error(await asError(res));
  return res.json();
}

export function downloadUrl(jobId: string, fileId: string): string {
  return `${API}/jobs/${jobId}/files/${fileId}/download`;
}

export function zipUrl(jobId: string): string {
  return `${API}/jobs/${jobId}/download-zip`;
}

export function resultDownloadUrl(jobId: string, resultId: string): string {
  return `${API}/jobs/${jobId}/results/${resultId}/download`;
}

export function resultsZipUrl(jobId: string): string {
  return `${API}/jobs/${jobId}/results-zip`;
}
