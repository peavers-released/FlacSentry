export interface FileRecord {
  id: number;
  sourcePath: string;
  sourceHash: string;
  sourceSize: number;
  sourceMtime: number;
  outputPath: string;
  outputSize: number;
  format: string;
  status: string;
  errorMessage?: string;
  processedAt: string;
  updatedAt: string;
}

export interface FormatStats {
  count: number;
  inputSize: number;
  outputSize: number;
}

export interface DatabaseStats {
  totalFiles: number;
  completedFiles: number;
  failedFiles: number;
  processingFiles: number;
  totalInputSize: number;
  totalOutputSize: number;
  byFormat: Record<string, FormatStats>;
  byStatus: Record<string, number>;
}

export interface StatusResponse {
  status: string;
  filesProcessed: number;
  filesInQueue: number;
  activeJobs: number;
  spaceSaved: number;
  uptimeSeconds: number;
}

export interface FilesResponse {
  files: FileRecord[];
  total: number;
  limit: number;
  offset: number;
}