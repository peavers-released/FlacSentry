import { useState, useEffect } from 'react';
import { api } from '../api';
import { formatBytes, formatDuration, calculateCompressionRatio } from '../utils';
import type {DatabaseStats, StatusResponse} from "../types.ts";

export function Dashboard() {
  const [status, setStatus] = useState<StatusResponse | null>(null);
  const [stats, setStats] = useState<DatabaseStats | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchData = async () => {
    try {
      setLoading(true);
      setError(null);
      const [statusData, statsData] = await Promise.all([
        api.getStatus(),
        api.getDatabaseStats()
      ]);
      setStatus(statusData);
      setStats(statsData);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch data');
    } finally {
      setLoading(false);
    }
  };

  const triggerScan = async () => {
    try {
      await api.triggerScan();
      // Refresh data after scan
      setTimeout(fetchData, 1000);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to trigger scan');
    }
  };

  useEffect(() => {
    fetchData();
    // Auto-refresh every 30 seconds
    const interval = setInterval(fetchData, 30000);
    return () => clearInterval(interval);
  }, []);

  if (loading) {
    return (
      <div className="flex justify-center items-center min-h-screen">
        <span className="loading loading-spinner loading-lg"></span>
      </div>
    );
  }

  if (error) {
    return (
      <div className="alert alert-error">
        <span>{error}</span>
        <button className="btn btn-sm" onClick={fetchData}>Retry</button>
      </div>
    );
  }

  const compressionRatio = stats
    ? calculateCompressionRatio(stats.totalInputSize, stats.totalOutputSize)
    : 0;

  return (
    <div className="container mx-auto p-6 space-y-6">
      {/* Header */}
      <div className="flex justify-between items-center">
        <h1 className="text-3xl font-bold">FlacSentry</h1>
        <div className="space-x-2">
          <button className="btn btn-primary" onClick={triggerScan}>
            Scan Now
          </button>
          <button className="btn btn-outline" onClick={fetchData}>
            Refresh
          </button>
        </div>
      </div>

      {/* Status Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="card bg-base-100">
          <div className="card-body p-4">
            <div className="stat p-0">
              <div className="stat-title">Status</div>
              <div className="stat-value text-success">{status?.status}</div>
              <div className="stat-desc">
                Uptime: {status ? formatDuration(status.uptimeSeconds) : '0s'}
              </div>
            </div>
          </div>
        </div>

        <div className="card bg-base-100">
          <div className="card-body p-4">
            <div className="stat p-0">
              <div className="stat-title">Files Processed</div>
              <div className="stat-value">{stats?.completedFiles || 0}</div>
              <div className="stat-desc">
                {stats?.failedFiles || 0} failed, {stats?.processingFiles || 0} processing
              </div>
            </div>
          </div>
        </div>

        <div className="card bg-base-100">
          <div className="card-body p-4">
            <div className="stat p-0">
              <div className="stat-title">Space Saved</div>
              <div className="stat-value text-primary">
                {formatBytes((stats?.totalInputSize || 0) - (stats?.totalOutputSize || 0))}
              </div>
              <div className="stat-desc">
                {compressionRatio.toFixed(1)}% compression ratio
              </div>
            </div>
          </div>
        </div>

        <div className="card bg-base-100">
          <div className="card-body p-4">
            <div className="stat p-0">
              <div className="stat-title">Total Size</div>
              <div className="stat-value">{formatBytes(stats?.totalInputSize || 0)}</div>
              <div className="stat-desc">
                → {formatBytes(stats?.totalOutputSize || 0)}
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Format Breakdown */}
      {stats && Object.keys(stats.byFormat).length > 0 && (
        <div className="card bg-base-100">
          <div className="card-body">
            <h2 className="card-title">Format Statistics</h2>
            <div className="overflow-x-auto">
              <table className="table table-sm">
                <thead>
                  <tr>
                    <th>Format</th>
                    <th>Files</th>
                    <th>Input Size</th>
                    <th>Output Size</th>
                    <th>Savings</th>
                  </tr>
                </thead>
                <tbody>
                  {Object.entries(stats.byFormat).map(([format, formatStats]) => (
                    <tr key={format}>
                      <td>
                        <span className="badge badge-outline uppercase">{format}</span>
                      </td>
                      <td>{formatStats.count}</td>
                      <td>{formatBytes(formatStats.inputSize)}</td>
                      <td>{formatBytes(formatStats.outputSize)}</td>
                      <td>
                        <span className="text-success">
                          {formatBytes(formatStats.inputSize - formatStats.outputSize)}
                          ({calculateCompressionRatio(formatStats.inputSize, formatStats.outputSize).toFixed(1)}%)
                        </span>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      )}

      {/* Status Breakdown */}
      {stats && Object.keys(stats.byStatus).length > 0 && (
        <div className="card bg-base-100">
          <div className="card-body">
            <h2 className="card-title">Processing Status</h2>
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
              {Object.entries(stats.byStatus).map(([status, count]) => (
                <div key={status} className="stat">
                  <div className="stat-title capitalize">{status}</div>
                  <div className="stat-value text-sm">{count}</div>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}