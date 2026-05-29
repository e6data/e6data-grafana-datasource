import { test, expect } from '@grafana/plugin-e2e';

// End-to-end smoke tests run against the docker-compose stack (Grafana + the
// mock e6data engine). They verify the golden path without a live cluster.

test('config editor renders and saves a healthy datasource', async ({
  createDataSourceConfigPage,
  page,
}) => {
  const configPage = await createDataSourceConfigPage({ type: 'e6data-queryengine-datasource' });

  await page.getByPlaceholder('engine.e6data.com').fill('mocke6');
  await page.getByPlaceholder('you@e6data.com').fill('dev@e6data.com');
  await page.getByPlaceholder('e6data access token').fill('dev-mock-token');

  // Save & test should succeed against the mock engine.
  await expect(configPage.saveAndTest()).toBeOK();
});

test('panel query against the mock engine returns rows', async ({
  panelEditPage,
  selectors,
}) => {
  await panelEditPage.datasource.set('e6data (mock)');
  await panelEditPage.setVisualization('Table');

  const editor = panelEditPage.getQueryEditorRow('A');
  await editor.locator('textarea, .monaco-editor').first().click();
  await panelEditPage.getByGrafanaSelector(selectors.components.CodeEditor.container).click();
  // The mock returns (id, name) regardless of SQL text.
  await panelEditPage.refreshPanel();

  await expect(panelEditPage.panel.fieldNames).toContainText(['id']);
});
