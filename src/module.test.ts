import { plugin } from './module';

describe('module', () => {
  it('exports a DataSourcePlugin with all editors registered', () => {
    expect(plugin).toBeDefined();
    expect(plugin.components.ConfigEditor).toBeDefined();
    expect(plugin.components.QueryEditor).toBeDefined();
    expect(plugin.components.VariableQueryEditor).toBeDefined();
  });
});
