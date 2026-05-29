import React from 'react';
import { render, screen, fireEvent } from '@testing-library/react';

import { ConfigEditor } from './ConfigEditor';

function setup(overrides: Partial<any> = {}) {
  const onOptionsChange = jest.fn();
  const options = {
    jsonData: {},
    secureJsonData: {},
    secureJsonFields: {},
    ...overrides,
  };
  render(<ConfigEditor options={options as any} onOptionsChange={onOptionsChange} />);
  return { onOptionsChange };
}

describe('ConfigEditor', () => {
  it('renders the connection and auth fields', () => {
    setup();
    expect(screen.getByPlaceholderText('engine.e6data.com')).toBeInTheDocument();
    expect(screen.getByPlaceholderText('you@e6data.com')).toBeInTheDocument();
  });

  it('updates host in jsonData', () => {
    const { onOptionsChange } = setup();
    fireEvent.change(screen.getByPlaceholderText('engine.e6data.com'), {
      target: { value: 'my-engine.e6data.com' },
    });
    expect(onOptionsChange).toHaveBeenCalledWith(
      expect.objectContaining({ jsonData: expect.objectContaining({ host: 'my-engine.e6data.com' }) })
    );
  });

  it('writes the access token into secureJsonData', () => {
    const { onOptionsChange } = setup();
    fireEvent.change(screen.getByPlaceholderText('e6data access token'), {
      target: { value: 'secret-token' },
    });
    expect(onOptionsChange).toHaveBeenCalledWith(
      expect.objectContaining({ secureJsonData: expect.objectContaining({ accessToken: 'secret-token' }) })
    );
  });
});
