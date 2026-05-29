import { DataSourceJsonData } from '@grafana/data';
import { DataQuery } from '@grafana/schema';

export type E6QueryFormat = 'table' | 'time_series' | 'logs';

export interface E6Query extends DataQuery {
  rawSql: string;
  format: E6QueryFormat;
  /** Optional per-query overrides of the datasource defaults. */
  catalog?: string;
  schema?: string;
}

export const DEFAULT_QUERY: Partial<E6Query> = {
  rawSql: '',
  format: 'table',
};

/** Non-secret datasource configuration (jsonData). */
export interface E6DataSourceOptions extends DataSourceJsonData {
  host?: string;
  port?: number;
  database?: string;
  catalog?: string;
  clusterName?: string;
  username?: string;

  tlsEnabled?: boolean;
  tlsSkipVerify?: boolean;

  queryTimeoutSeconds?: number;
  maxRows?: number;
  maxConcurrentQueries?: number;
  allowPrivateNetworks?: boolean;

  // Resilience / behavior (parity with the Databricks datasource).
  retries?: number;
  retryPauseSeconds?: number;
  metadataCacheTtlSeconds?: number;
  defaultQueryFormat?: E6QueryFormat;
  debug?: boolean;
}

/**
 * Secret fields. Only the presence booleans are sent to the browser by Grafana;
 * the values themselves are write-only and stay server-side.
 */
export interface E6SecureJsonData {
  accessToken?: string;
  caCert?: string;
}

/** Column metadata returned by the backend `columns` resource. */
export interface E6Column {
  name: string;
  type: string;
}
