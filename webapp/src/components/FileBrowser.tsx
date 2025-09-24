import { useState, useEffect } from 'react';
import { api } from '../api';
import { formatBytes, formatDate, getStatusBadgeClass } from '../utils';
import type {FileRecord} from "../types.ts";

export function FileBrowser() {
  const [files, setFiles] = useState<FileRecord[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Pagination
  const [currentPage, setCurrentPage] = useState(1);
  const [pageSize] = useState(50);

  // Filters
  const [statusFilter, setStatusFilter] = useState('');
  const [formatFilter, setFormatFilter] = useState('');

  const fetchFiles = async () => {
    try {
      setLoading(true);
      setError(null);
      const response = await api.getFiles({
        limit: pageSize,
        offset: (currentPage - 1) * pageSize,
        status: statusFilter || undefined,
        format: formatFilter || undefined,
      });
      setFiles(response.files || []);
      setTotal(response.total);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch files');
    } finally {
      setLoading(false);
    }
  };

  const clearRecords = async (options?: { status?: string; format?: string; all?: boolean }) => {
    if (!confirm('Are you sure you want to clear these records? This action cannot be undone.')) {
      return;
    }

    try {
      const result = await api.clearRecords(options);
      alert(`Cleared ${result.deleted} records`);
      setCurrentPage(1);
      fetchFiles();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to clear records');
    }
  };

  useEffect(() => {
    fetchFiles();
  }, [currentPage, statusFilter, formatFilter]);

  const totalPages = Math.ceil(total / pageSize);

  if (loading) {
    return (
      <div className="flex justify-center items-center p-8">
        <span className="loading loading-spinner loading-lg"></span>
      </div>
    );
  }

  return (
    <div className="container mx-auto p-6 space-y-6">
      {/* Header */}
      <div className="flex justify-between items-center">
        <h1 className="text-3xl font-bold">Processed Files</h1>
        <div className="dropdown dropdown-end">
          <div tabIndex={0} role="button" className="btn btn-error">
            Clear Records
          </div>
          <ul tabIndex={0} className="dropdown-content menu bg-base-100 rounded-box z-1 w-52 p-2">
            <li><button onClick={() => clearRecords({ all: true })}>Clear All Records</button></li>
            <li><button onClick={() => clearRecords({ status: 'failed' })}>Clear Failed Only</button></li>
            <li><button onClick={() => clearRecords({ status: 'completed' })}>Clear Completed Only</button></li>
          </ul>
        </div>
      </div>

      {/* Filters */}
      <div className="flex flex-wrap gap-4 items-center">
        <div className="form-control">
          <label className="label">
            <span className="label-text">Status</span>
          </label>
          <select
            className="select select-bordered select-sm"
            value={statusFilter}
            onChange={(e) => {
              setStatusFilter(e.target.value);
              setCurrentPage(1);
            }}
          >
            <option value="">All Status</option>
            <option value="completed">Completed</option>
            <option value="failed">Failed</option>
            <option value="processing">Processing</option>
          </select>
        </div>

        <div className="form-control">
          <label className="label">
            <span className="label-text">Format</span>
          </label>
          <select
            className="select select-bordered select-sm"
            value={formatFilter}
            onChange={(e) => {
              setFormatFilter(e.target.value);
              setCurrentPage(1);
            }}
          >
            <option value="">All Formats</option>
            <option value="alac">ALAC</option>
            <option value="aac">AAC</option>
            <option value="mp3">MP3</option>
            <option value="opus">Opus</option>
          </select>
        </div>
      </div>

      {error && (
        <div className="alert alert-error">
          <span>{error}</span>
          <button className="btn btn-sm" onClick={fetchFiles}>Retry</button>
        </div>
      )}

      {/* Files Table */}
      <div className="card bg-base-100">
        <div className="card-body">
          <div className="flex justify-between items-center mb-4">
            <h2 className="card-title">Files</h2>
            <div className="badge badge-lg badge-neutral">
              Total: {total.toLocaleString()} files
            </div>
          </div>
          <div className="overflow-x-auto">
            <table className="table table-sm">
              <thead>
                <tr>
                  <th>Source File</th>
                  <th>Status</th>
                  <th>Format</th>
                  <th>Input Size</th>
                  <th>Output Size</th>
                  <th>Savings</th>
                  <th>Processed</th>
                </tr>
              </thead>
              <tbody>
                {files.length === 0 ? (
                  <tr>
                    <td colSpan={7} className="text-center py-8 text-base-content/60">
                      No files found. Add audio files to the input directory to get started.
                    </td>
                  </tr>
                ) : (
                  files.map((file) => (
                    <tr key={file.id} className="hover">
                    <td>
                      <div className="max-w-xs">
                        <div className="font-medium truncate" title={file.sourcePath}>
                          {file.sourcePath}
                        </div>
                        {file.errorMessage && (
                          <div className="text-xs text-error mt-1" title={file.errorMessage}>
                            {file.errorMessage.substring(0, 50)}...
                          </div>
                        )}
                      </div>
                    </td>
                    <td>
                      <span className={`badge ${getStatusBadgeClass(file.status)}`}>
                        {file.status}
                      </span>
                    </td>
                    <td>
                      <span className="badge badge-outline uppercase">{file.format}</span>
                    </td>
                    <td>{formatBytes(file.sourceSize)}</td>
                    <td>{formatBytes(file.outputSize)}</td>
                    <td>
                      {file.status === 'completed' && file.sourceSize > 0 && (
                        <span className="text-success">
                          {formatBytes(file.sourceSize - file.outputSize)}
                          <div className="text-xs">
                            ({(((file.sourceSize - file.outputSize) / file.sourceSize) * 100).toFixed(1)}%)
                          </div>
                        </span>
                      )}
                    </td>
                    <td>
                      <div className="text-xs">
                        {formatDate(file.processedAt)}
                      </div>
                    </td>
                  </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>

          {/* Pagination */}
          {totalPages > 1 && (
            <div className="flex justify-center mt-4">
              <div className="join">
                <button
                  className="join-item btn btn-sm"
                  onClick={() => setCurrentPage(Math.max(1, currentPage - 1))}
                  disabled={currentPage === 1}
                >
                  «
                </button>

                {/* Page numbers */}
                {Array.from({ length: Math.min(5, totalPages) }, (_, i) => {
                  let pageNum;
                  if (totalPages <= 5) {
                    pageNum = i + 1;
                  } else if (currentPage <= 3) {
                    pageNum = i + 1;
                  } else if (currentPage >= totalPages - 2) {
                    pageNum = totalPages - 4 + i;
                  } else {
                    pageNum = currentPage - 2 + i;
                  }

                  return (
                    <button
                      key={pageNum}
                      className={`join-item btn btn-sm ${currentPage === pageNum ? 'btn-active' : ''}`}
                      onClick={() => setCurrentPage(pageNum)}
                    >
                      {pageNum}
                    </button>
                  );
                })}

                <button
                  className="join-item btn btn-sm"
                  onClick={() => setCurrentPage(Math.min(totalPages, currentPage + 1))}
                  disabled={currentPage === totalPages}
                >
                  »
                </button>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}