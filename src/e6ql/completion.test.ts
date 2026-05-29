// registerE6QLCompletion dedups providers via a module-level Set, so reset the
// module between tests to get a fresh registration each time.
function freshRegister() {
  let mod: typeof import('./completion');
  jest.isolateModules(() => {
    mod = require('./completion');
  });
  return mod!.registerE6QLCompletion;
}

function makeMonaco() {
  let provider: any;
  const monaco: any = {
    languages: {
      registerCompletionItemProvider: (_lang: string, p: any) => {
        provider = p;
      },
      CompletionItemKind: { Keyword: 1, Snippet: 2, Struct: 3 },
    },
  };
  return { monaco, getProvider: () => provider };
}

const model = { getWordUntilPosition: () => ({ startColumn: 1, endColumn: 1 }) };
const position = { lineNumber: 1, column: 1 };

describe('registerE6QLCompletion', () => {
  it('offers keywords, macros, and table names', async () => {
    const register = freshRegister();
    const { monaco, getProvider } = makeMonaco();
    const datasource: any = { getTables: jest.fn().mockResolvedValue(['orders', 'customers']) };
    register(monaco, datasource, (() => ({ catalog: 'hive', schema: 'public' })) as any);

    const result = await getProvider().provideCompletionItems(model, position);
    const labels = result.suggestions.map((s: any) => s.label);
    expect(labels).toContain('SELECT');
    expect(labels).toContain('$__timeFilter()');
    expect(labels).toContain('orders');
    expect(datasource.getTables).toHaveBeenCalledWith('hive', 'public');
  });

  it('does not throw if metadata lookup fails', async () => {
    const register = freshRegister();
    const { monaco, getProvider } = makeMonaco();
    const datasource: any = { getTables: jest.fn().mockRejectedValue(new Error('boom')) };
    register(monaco, datasource, (() => ({ schema: 'public' })) as any);

    const result = await getProvider().provideCompletionItems(model, position);
    expect(result.suggestions.length).toBeGreaterThan(0); // keywords/macros still returned
  });
});
