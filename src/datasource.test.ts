import { of } from 'rxjs';

import { DataSource } from './datasource';
import { E6Query } from './types';

jest.mock('@grafana/runtime', () => ({
  ...jest.requireActual('@grafana/runtime'),
  getTemplateSrv: () => ({
    replace: (s: string) => (s ? s.replace(/\$region/g, 'us-east') : s),
  }),
}));

function makeDS(): DataSource {
  return new DataSource({
    id: 1,
    uid: 'e6',
    type: 'e6data-queryengine-datasource',
    name: 'e6data',
    jsonData: {},
    meta: {} as any,
    readOnly: false,
    access: 'proxy',
  } as any);
}

describe('DataSource', () => {
  it('resolves template variables in SQL', () => {
    const ds = makeDS();
    const q: E6Query = { refId: 'A', format: 'table', rawSql: 'SELECT * FROM t WHERE region = $region' };
    const out = ds.applyTemplateVariables(q, {});
    expect(out.rawSql).toContain('us-east');
  });

  it('filters out empty queries', () => {
    const ds = makeDS();
    expect(ds.filterQuery({ refId: 'A', format: 'table', rawSql: '' })).toBe(false);
    expect(ds.filterQuery({ refId: 'A', format: 'table', rawSql: '   ' })).toBe(false);
    expect(ds.filterQuery({ refId: 'A', format: 'table', rawSql: 'SELECT 1' })).toBe(true);
  });

  it('returns the default query', () => {
    const ds = makeDS();
    expect(ds.getDefaultQuery().format).toBe('table');
  });

  it('returns no options for an empty metricFindQuery', async () => {
    const ds = makeDS();
    await expect(ds.metricFindQuery('')).resolves.toEqual([]);
  });

  it('maps the first result column to variable options', async () => {
    const ds = makeDS();
    const frame = { fields: [{ values: ['us-east', 'eu-west'] }] };
    jest.spyOn(ds as any, 'query').mockReturnValue(of({ data: [frame] }));
    const opts = await ds.metricFindQuery('SELECT DISTINCT region FROM sales');
    expect(opts).toEqual([{ text: 'us-east' }, { text: 'eu-west' }]);
  });

  it('resolves template variables in catalog and schema overrides', () => {
    const ds = makeDS();
    const out = ds.applyTemplateVariables(
      { refId: 'A', format: 'table', rawSql: 'select 1', catalog: '$region', schema: 's' },
      {}
    );
    expect(out.catalog).toBe('us-east');
    expect(out.schema).toBe('s');
  });

  describe('resource helpers POST to the right routes', () => {
    it('catalogs/schemas/tables/columns', async () => {
      const ds = makeDS();
      const post = jest.spyOn(ds as any, 'postResource').mockResolvedValue(['x']);
      await ds.getCatalogs();
      expect(post).toHaveBeenCalledWith('catalogs', {});
      await ds.getSchemas('hive');
      expect(post).toHaveBeenCalledWith('schemas', { catalog: 'hive' });
      await ds.getTables('hive', 'public');
      expect(post).toHaveBeenCalledWith('tables', { catalog: 'hive', schema: 'public' });
      await ds.getColumns('hive', 'public', 'orders');
      expect(post).toHaveBeenCalledWith('columns', { catalog: 'hive', schema: 'public', table: 'orders' });
    });

    it('validate and cancel', async () => {
      const ds = makeDS();
      const post = jest.spyOn(ds as any, 'postResource').mockResolvedValue({ valid: true });
      await ds.validateSql('select 1', 'hive', 'public');
      expect(post).toHaveBeenCalledWith('validate', { sql: 'select 1', catalog: 'hive', schema: 'public' });
      await ds.cancelQuery('q-1');
      expect(post).toHaveBeenCalledWith('cancel', { queryId: 'q-1' });
    });
  });
});
