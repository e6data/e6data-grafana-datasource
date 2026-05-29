import React from 'react';
import { CodeEditor, InlineField, Stack } from '@grafana/ui';

import { E6Query } from '../types';

interface VariableQueryProps {
  query: E6Query;
  onChange: (query: E6Query, definition: string) => void;
}

/**
 * Editor for template-variable queries. The first column of the result becomes
 * the variable's options (see DataSource.metricFindQuery). Example:
 *   SELECT DISTINCT region FROM sales
 */
export function VariableQueryEditor({ query, onChange }: VariableQueryProps) {
  const onSqlChange = (rawSql: string) => {
    const next: E6Query = { ...query, rawSql, format: 'table', refId: query?.refId ?? 'variable' };
    onChange(next, rawSql);
  };

  return (
    <Stack direction="column" gap={1}>
      <InlineField label="Variable query" labelWidth={16} grow tooltip="The first column of the result populates the variable's values">
        <CodeEditor
          language="sql"
          value={query?.rawSql ?? ''}
          height={120}
          showMiniMap={false}
          onBlur={onSqlChange}
        />
      </InlineField>
    </Stack>
  );
}
