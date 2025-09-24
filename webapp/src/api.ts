import type {DatabaseStats, FilesResponse, StatusResponse} from "./types.ts";

const API_BASE = '/api';

class ApiError extends Error {
  status: number;

  constructor(status: number, message: string) {
    super(message);
    this.status = status;
    this.name = 'ApiError';
  }
}

async function fetchApi<T>(endpoint: string): Promise<T> {
  const response = await fetch(`${API_BASE}${endpoint}`);

  if (!response.ok) {
    throw new ApiError(response.status, `API request failed: ${response.statusText}`);
  }

  return response.json();
}

export const api = {
  // Get service status
  getStatus: (): Promise<StatusResponse> => fetchApi('/status'),

  // Get database statistics
  getDatabaseStats: (): Promise<DatabaseStats> => fetchApi('/database/stats'),

  // Get files with pagination and filtering
  getFiles: (params?: {
    limit?: number;
    offset?: number;
    status?: string;
    format?: string;
  }): Promise<FilesResponse> => {
    const searchParams = new URLSearchParams();

    if (params?.limit) searchParams.set('limit', params.limit.toString());
    if (params?.offset) searchParams.set('offset', params.offset.toString());
    if (params?.status) searchParams.set('status', params.status);
    if (params?.format) searchParams.set('format', params.format);

    const query = searchParams.toString();
    return fetchApi(`/database/files${query ? `?${query}` : ''}`);
  },

  // Clear database records
  clearRecords: async (params?: {
    all?: boolean;
    status?: string;
    format?: string;
  }): Promise<{ deleted: number }> => {
    const searchParams = new URLSearchParams();

    if (params?.all) searchParams.set('all', 'true');
    if (params?.status) searchParams.set('status', params.status);
    if (params?.format) searchParams.set('format', params.format);

    const query = searchParams.toString();
    const response = await fetch(`${API_BASE}/database/clear${query ? `?${query}` : ''}`, {
      method: 'DELETE'
    });

    if (!response.ok) {
      throw new ApiError(response.status, `Clear request failed: ${response.statusText}`);
    }

    return response.json();
  },

  // Trigger scan
  triggerScan: async (): Promise<{ status: string }> => {
    const response = await fetch(`${API_BASE}/scan`, { method: 'POST' });

    if (!response.ok) {
      throw new ApiError(response.status, `Scan request failed: ${response.statusText}`);
    }

    return response.json();
  }
};