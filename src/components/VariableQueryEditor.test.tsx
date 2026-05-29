import React from 'react';
import { render, screen, fireEvent } from '@testing-library/react';

jest.mock('@grafana/ui', () => {
  const actual = jest.requireActual('@grafana/ui');
  return {
    ...actual,
    CodeEditor: (props: any) => (
      <textarea data-testid="code" defaultValue={props.value} onBlur={(e) => props.onBlur?.(e.currentTarget.value)} />
    ),
  };
});

import { VariableQueryEditor } from './VariableQueryEditor';

describe('VariableQueryEditor', () => {
  it('emits the SQL as the variable definition on blur', () => {
    const onChange = jest.fn();
    render(<VariableQueryEditor query={{ refId: 'A', format: 'table', rawSql: '' } as any} onChange={onChange} />);
    fireEvent.blur(screen.getByTestId('code'), { target: { value: 'SHOW SCHEMAS' } });
    expect(onChange).toHaveBeenCalledWith(
      expect.objectContaining({ rawSql: 'SHOW SCHEMAS', format: 'table' }),
      'SHOW SCHEMAS'
    );
  });
});
