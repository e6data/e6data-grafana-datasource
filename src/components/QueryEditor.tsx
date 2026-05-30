import React, { useState } from 'react';
import { QueryEditorProps, SelectableValue } from '@grafana/data';
import { Button, CodeEditor, InlineField, Input, Select, Stack } from '@grafana/ui';

import { DataSource } from '../datasource';
import { registerE6QLCompletion } from '../e6ql/completion';
import { E6DataSourceOptions, E6Query, E6QueryFormat } from '../types';

type Props = QueryEditorProps<DataSource, E6Query, E6DataSourceOptions>;

const formatOptions: Array<SelectableValue<E6QueryFormat>> = [
  { label: 'Table', value: 'table' },
  { label: 'Time series', value: 'time_series' },
  { label: 'Logs', value: 'logs' },
];

export function QueryEditor({ query, onChange, onRunQuery, datasource }: Props) {
  const [validation, setValidation] = useState<string | null>(null);

  // Pre-fill catalog/schema from the datasource defaults the first time this
  // editor renders for a query that has neither set. The values then persist
  // on the query object so the user can see and tweak them.
  React.useEffect(() => {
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

  const onSqlChange = (rawSql: string) => onChange({ ...query, rawSql });

  const onFormatChange = (v: SelectableValue<E6QueryFormat>) => {
    onChange({ ...query, format: v.value ?? 'table' });
    onRunQuery();
  };

  const onValidate = async () => {
    const result = await datasource.validateSql(query.rawSql ?? '', query.catalog, query.schema);
    setValidation(result.valid ? 'Valid' : result.error ?? 'Invalid');
  };

  return (
    <Stack direction="column" gap={1}>
      <Stack gap={1} wrap="wrap">
        <InlineField label="Format" labelWidth={10}>
          <Select width={20} options={formatOptions} value={query.format ?? 'table'} onChange={onFormatChange} />
        </InlineField>
        <InlineField label="Catalog" labelWidth={10} tooltip="Catalog to run against (defaults to the datasource catalog)">
          <Input
            width={20}
            value={query.catalog ?? ''}
            placeholder={datasource.defaultCatalog || 'catalog'}
            onChange={(e) => onChange({ ...query, catalog: e.currentTarget.value })}
          />
        </InlineField>
        <InlineField label="Schema" labelWidth={10} tooltip="Schema/database to run against (defaults to the datasource database)">
          <Input
            width={20}
            value={query.schema ?? ''}
            placeholder={datasource.defaultSchema || 'schema'}
            onChange={(e) => onChange({ ...query, schema: e.currentTarget.value })}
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
