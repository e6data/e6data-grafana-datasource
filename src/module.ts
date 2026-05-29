import { DataSourcePlugin } from '@grafana/data';

import { ConfigEditor } from './components/ConfigEditor';
import { QueryEditor } from './components/QueryEditor';
import { VariableQueryEditor } from './components/VariableQueryEditor';
import { DataSource } from './datasource';
import { E6DataSourceOptions, E6Query } from './types';

export const plugin = new DataSourcePlugin<DataSource, E6Query, E6DataSourceOptions>(DataSource)
  .setConfigEditor(ConfigEditor)
  .setQueryEditor(QueryEditor)
  .setVariableQueryEditor(VariableQueryEditor);

// Annotations are enabled via plugin.json ("annotations": true) and use the
// standard query editor; the backend returns frames that Grafana maps to events.
