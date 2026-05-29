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
        <InlineField label="Catalog" labelWidth={10} tooltip="Overrides the datasource default catalog">
          <Input width={20} value={query.catalog ?? ''} onChange={(e) => onChange({ ...query, catalog: e.currentTarget.value })} />
        </InlineField>
        <InlineField label="Schema" labelWidth={10} tooltip="Overrides the datasource default schema/database">
          <Input width={20} value={query.schema ?? ''} onChange={(e) => onChange({ ...query, schema: e.currentTarget.value })} />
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
