export type FileState =
  | "uploaded"
  | "converting"
  | "converted"
  | "error"
  | "downloaded";

export interface OutputFormat {
  key: string;
  label: string;
  ext: string;
  mime: string;
  lossy: boolean;
}

export interface Limits {
  maxFiles: number;
  maxFileSize: number;
  maxFileSizeMB: number;
}

export interface FormatsResponse {
  outputFormats: OutputFormat[];
  limits: Limits;
}

/** A file as tracked by the server, augmented with client-only fields. */
export interface ConvFile {
  id: string;
  originalName: string;
  sourceFormat: string;
  width: number;
  height: number;
  size: number;
  state: FileState;
  targetFormat?: string;
  outputName?: string;
  outputSize?: number;
  error?: string;
  // client-only
  previewUrl?: string;
}

export interface Rejected {
  name: string;
  reason: string;
}

export interface UploadResponse {
  jobId: string;
  files: ConvFile[];
  rejected: Rejected[];
}

export interface ConvertItem {
  fileId: string;
  targetFormat: string;
  quality: number;
  maxDimension: number;
  stripMetadata: boolean;
}

/** A downloadable output not tied 1:1 to an input file (PDF, or PDF pages). */
export interface ConvResult {
  id: string;
  name: string;
  format: string;
  size: number;
  state: FileState;
}

export interface ResultsResponse {
  jobId: string;
  results: ConvResult[];
}
