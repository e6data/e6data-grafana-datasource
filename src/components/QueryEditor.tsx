import React, { useEffect, useState } from 'react';
import { QueryEditorProps, SelectableValue } from '@grafana/data';
import { Button, CodeEditor, InlineField, Select, Stack } from '@grafana/ui';

import { DataSource } from '../datasource';
import { registerE6QLCompletion } from '../e6ql/completion';
import { E6DataSourceOptions, E6Query, E6QueryFormat } from '../types';

type Props = QueryEditorProps<DataSource, E6Query, E6DataSourceOptions>;

const formatOptions: Array<SelectableValue<E6QueryFormat>> = [
  { label: 'Table', value: 'table' },
  { label: 'Time series', value: 'time_series' },
  { label: 'Logs', value: 'logs' },
];

const toOption = (v: string): SelectableValue<string> => ({ label: v, value: v });

export function QueryEditor({ query, onChange, onRunQuery, datasource }: Props) {
  const [validation, setValidation] = useState<string | null>(null);
  const [catalogs, setCatalogs] = useState<string[]>([]);
  const [catalogsLoading, setCatalogsLoading] = useState(false);
  const [schemas, setSchemas] = useState<string[]>([]);
  const [schemasLoading, setSchemasLoading] = useState(false);

  // Pre-fill catalog/schema from the datasource defaults the first time this
  // editor renders for a query that has neither set. The values then persist
  // on the query object so the user can see and tweak them.
  useEffect(() => {
    const patch: Partial<E6Query> = {};
    if (query.catalog === undefined && datasource.defaultCatalog) {
      patch.catalog = datasource.defaultCatalog;
    }
    if (query.schema === undefined && datasource.defaultSchema) {
      patch.schema = datasource.defaultSchema;
    }
    if (Object.keys(patch).length) {
      onChange({ ...query, ...patch });
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Load catalog list from the engine on mount.
  useEffect(() => {
    let cancelled = false;
    setCatalogsLoading(true);
    datasource
      .getCatalogs()
      .then((c) => { if (!cancelled) { setCatalogs(c ?? []); } })
      .catch(() => { if (!cancelled) { setCatalogs([]); } })
      .finally(() => { if (!cancelled) { setCatalogsLoading(false); } });
    return () => { cancelled = true; };
  }, [datasource]);

  // Reload schemas whenever the selected catalog changes.
  const currentCatalog = query.catalog ?? datasource.defaultCatalog;
  useEffect(() => {
    if (!currentCatalog) {
      setSchemas([]);
      return;
    }
    let cancelled = false;
    setSchemasLoading(true);
    datasource
      .getSchemas(currentCatalog)
      .then((s) => { if (!cancelled) { setSchemas(s ?? []); } })
      .catch(() => { if (!cancelled) { setSchemas([]); } })
      .finally(() => { if (!cancelled) { setSchemasLoading(false); } });
    return () => { cancelled = true; };
  }, [datasource, currentCatalog]);

  const onSqlChange = (rawSql: string) => onChange({ ...query, rawSql });

  const onFormatChange = (v: SelectableValue<E6QueryFormat>) => {
    onChange({ ...query, format: v.value ?? 'table' });
    onRunQuery();
  };

  const onCatalogChange = (v: SelectableValue<string>) => {
    // Reset schema when catalog changes — the previous schema very likely
    // doesn't exist in the new catalog and would silently misroute the query.
    onChange({ ...query, catalog: v.value ?? undefined, schema: undefined });
  };

  const onSchemaChange = (v: SelectableValue<string>) => {
    onChange({ ...query, schema: v.value ?? undefined });
  };

  const onValidate = async () => {
    const result = await datasource.validateSql(query.rawSql ?? '', query.catalog, query.schema);
    setValidation(result.valid ? 'Valid' : result.error ?? 'Invalid');
  };

  const catalogOptions = catalogs.map(toOption);
  const schemaOptions = schemas.map(toOption);

  return (
    <Stack direction="column" gap={1}>
      <Stack gap={1} wrap="wrap">
        <InlineField label="Format" labelWidth={10}>
          <Select width={20} options={formatOptions} value={query.format ?? 'table'} onChange={onFormatChange} />
        </InlineField>
        <InlineField label="Catalog" labelWidth={10} tooltip="Catalog to run against (defaults to the datasource catalog)">
          <Select
            width={20}
            options={catalogOptions}
            value={query.catalog ? toOption(query.catalog) : null}
            placeholder={datasource.defaultCatalog || 'catalog'}
            onChange={onCatalogChange}
            isLoading={catalogsLoading}
            isClearable
            allowCustomValue
          />
        </InlineField>
        <InlineField label="Schema" labelWidth={10} tooltip="Schema/database to run against (defaults to the datasource database)">
          <Select
            width={20}
            options={schemaOptions}
            value={query.schema ? toOption(query.schema) : null}
            placeholder={datasource.defaultSchema || 'schema'}
            onChange={onSchemaChange}
            isLoading={schemasLoading}
            isClearable
            allowCustomValue
            disabled={!currentCatalog}
          />
        </InlineField>
        <Button variant="secondary" onClick={onValidate}>Validate</Button>
        <Button variant="primary" onClick={onRunQuery}>Run query</Button>
        {validation && <span data-testid="validation">{validation}</span>}
      </Stack>

      <CodeEditor
        language="sql"
        value={query.rawSql ?? ''}
        height={220}
        showMiniMap={false}
        showLineNumbers
        onBlur={onSqlChange}
        onSave={(v) => {
          onSqlChange(v);
          onRunQuery();
        }}
        onEditorDidMount={(_editor, monaco) => registerE6QLCompletion(monaco, datasource, () => query)}
      />
    </Stack>
  );
}
