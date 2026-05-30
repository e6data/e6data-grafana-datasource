import { DataFrame, DataSourceInstanceSettings, MetricFindValue, ScopedVars } from '@grafana/data';
import { DataSourceWithBackend, getTemplateSrv } from '@grafana/runtime';
import { lastValueFrom } from 'rxjs';

import { DEFAULT_QUERY, E6DataSourceOptions, E6Query, E6QueryFormat } from './types';

export class DataSource extends DataSourceWithBackend<E6Query, E6DataSourceOptions> {
  private readonly defaultFormat: E6QueryFormat;
  /** Datasource-level defaults exposed to the QueryEditor for pre-fill and placeholder hints. */
  readonly defaultCatalog: string;
  readonly defaultSchema: string;

  constructor(instanceSettings: DataSourceInstanceSettings<E6DataSourceOptions>) {
    super(instanceSettings);
    this.defaultFormat = instanceSettings.jsonData?.defaultQueryFormat ?? 'table';
    this.defaultCatalog = instanceSettings.jsonData?.catalog ?? '';
    this.defaultSchema = instanceSettings.jsonData?.database ?? '';
  }

  getDefaultQuery(): Partial<E6Query> {
    return {
      ...DEFAULT_QUERY,
      format: this.defaultFormat,
      catalog: this.defaultCatalog || undefined,
      schema: this.defaultSchema || undefined,
    };
  }

  /**
   * Resolve dashboard template variables in the SQL before it is sent to the
   * backend. The backend only expands the time macros ($__timeFilter, etc.).
   */
  applyTemplateVariables(query: E6Query, scopedVars: ScopedVars): E6Query {
    return {
      ...query,
      rawSql: getTemplateSrv().replace(query.rawSql ?? '', scopedVars),
      catalog: query.catalog ? getTemplateSrv().replace(query.catalog, scopedVars) : query.catalog,
      schema: query.schema ? getTemplateSrv().replace(query.schema, scopedVars) : query.schema,
    };
  }

  /** Don't dispatch empty queries (e.g. while the editor is being typed in). */
  filterQuery(query: E6Query): boolean {
    return !!query.rawSql && query.rawSql.trim() !== '';
  }

  /** Template variable support: run the SQL and map the first column to options. */
  async metricFindQuery(query: E6Query | string, options?: any): Promise<MetricFindValue[]> {
    const rawSql = typeof query === 'string' ? query : query?.rawSql;
    if (!rawSql || rawSql.trim() === '') {
      return [];
    }
    const target: E6Query = {
      refId: 'metricFindQuery',
      format: 'table',
      ...(typeof query === 'object' ? query : {}),
      rawSql,
    };
    const response = await lastValueFrom(
      this.query({ ...(options ?? {}), targets: [target] } as any)
    );
    const frame = response?.data?.[0] as DataFrame | undefined;
    if (!frame || frame.fields.length === 0) {
      return [];
    }
    const field = frame.fields[0];
    const out: MetricFindValue[] = [];
    for (let i = 0; i < field.values.length; i++) {
      const v = (field.values as any).get ? (field.values as any).get(i) : (field.values as any)[i];
      if (v !== null && v !== undefined) {
        out.push({ text: String(v) });
      }
    }
    return out;
  }

  // --- Resource helpers powering the editor's schema-aware autocomplete ---
  // sqlds reads options from the POST body and returns a bare string[].

  getCatalogs(): Promise<string[]> {
    return this.postResource('catalogs', {});
  }
  getSchemas(catalog: string): Promise<string[]> {
    return this.postResource('schemas', { catalog });
  }
  getTables(catalog: string, schema: string): Promise<string[]> {
    return this.postResource('tables', { catalog, schema });
  }
  getColumns(catalog: string, schema: string, table: string): Promise<string[]> {
    return this.postResource('columns', { catalog, schema, table });
  }

  /** Server-side SQL validation (dry run). */
  validateSql(rawSql: string, catalog?: string, schema?: string): Promise<{ valid: boolean; error?: string }> {
    return this.postResource('validate', { sql: rawSql, catalog, schema });
  }

  /** Live cluster lifecycle (active / suspended / resuming / …) from the engine. */
  getClusterStatus(): Promise<{ status: string; ready: boolean; error?: string }> {
    return this.getResource('cluster-status');
  }

  /** Cancel an in-flight query by engine query id. */
  cancelQuery(queryId: string): Promise<{ ok: boolean; error?: string }> {
    return this.postResource('cancel', { queryId });
  }
}
