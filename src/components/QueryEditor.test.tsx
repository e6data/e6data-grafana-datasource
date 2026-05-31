import React from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';

// Mock the Monaco-based CodeEditor (jsdom can't run Monaco) with a textarea.
jest.mock('@grafana/ui', () => {
  const actual = jest.requireActual('@grafana/ui');
  return {
    ...actual,
    CodeEditor: (props: any) => (
      <textarea
        data-testid="code"
        defaultValue={props.value}
        onBlur={(e) => props.onBlur?.(e.currentTarget.value)}
      />
    ),
  };
});

import { QueryEditor } from './QueryEditor';

function setup(overrides: Partial<any> = {}) {
  const onChange = jest.fn();
  const onRunQuery = jest.fn();
  const datasource = {
    validateSql: jest.fn().mockResolvedValue({ valid: true }),
    getCatalogs: jest.fn().mockResolvedValue([]),
    getSchemas: jest.fn().mockResolvedValue([]),
    getTables: jest.fn().mockResolvedValue([]),
    defaultCatalog: '',
    defaultSchema: '',
  };
  const query = { refId: 'A', format: 'table', rawSql: 'SELECT 1' };
  render(
    <QueryEditor
      query={query as any}
      onChange={onChange}
      onRunQuery={onRunQuery}
      datasource={datasource as any}
      {...overrides}
    />
  );
  return { onChange, onRunQuery, datasource };
}

describe('QueryEditor', () => {
  it('runs the query on Run query', () => {
    const { onRunQuery } = setup();
    fireEvent.click(screen.getByText('Run query'));
    expect(onRunQuery).toHaveBeenCalled();
  });

  it('updates rawSql on blur', () => {
    const { onChange } = setup();
    const code = screen.getByTestId('code');
    fireEvent.blur(code, { target: { value: 'SELECT 2' } });
    expect(onChange).toHaveBeenCalledWith(expect.objectContaining({ rawSql: 'SELECT 2' }));
  });

  it('validates via the datasource and shows the result', async () => {
    const { datasource } = setup();
    fireEvent.click(screen.getByText('Validate'));
    expect(datasource.validateSql).toHaveBeenCalled();
    await waitFor(() => expect(screen.getByTestId('validation')).toHaveTextContent('Valid'));
  });
});
