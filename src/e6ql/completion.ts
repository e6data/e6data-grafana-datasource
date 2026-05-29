import type { Monaco } from '@grafana/ui';

import { DataSource } from '../datasource';
import { E6Query } from '../types';
import { E6_MACROS, SQL_KEYWORDS } from './language';

// Track languages we've already registered a provider for, so re-mounting the
// editor does not stack duplicate providers.
const registered = new Set<string>();

/**
 * registerE6QLCompletion installs a schema-aware completion provider for the SQL
 * language. It offers SQL keywords, Grafana time macros, and table names for the
 * query's active catalog/schema (fetched lazily from the backend metadata
 * resources). Column-level, alias-aware completion is a planned enhancement.
 */
export function registerE6QLCompletion(monaco: Monaco, datasource: DataSource, getQuery: () => E6Query): void {
  const language = 'sql';
  if (registered.has(language)) {
    return;
  }
  registered.add(language);

  monaco.languages.registerCompletionItemProvider(language, {
    triggerCharacters: [' ', '.', '$'],
    async provideCompletionItems(model: any, position: any) {
      const word = model.getWordUntilPosition(position);
      const range = {
        startLineNumber: position.lineNumber,
        endLineNumber: position.lineNumber,
        startColumn: word.startColumn,
        endColumn: word.endColumn,
      };

      const Kind = monaco.languages.CompletionItemKind;
      const suggestions: any[] = [];

      for (const kw of SQL_KEYWORDS) {
        suggestions.push({ label: kw, kind: Kind.Keyword, insertText: kw, range });
      }
      for (const macro of E6_MACROS) {
        suggestions.push({ label: macro, kind: Kind.Snippet, insertText: macro, range, detail: 'Grafana macro' });
      }

      try {
        const q = getQuery();
        const catalog = q.catalog ?? '';
        const schema = q.schema ?? '';
        if (schema) {
          const tables = await datasource.getTables(catalog, schema);
          for (const t of tables ?? []) {
            suggestions.push({ label: t, kind: Kind.Struct, insertText: t, range, detail: `table (${schema})` });
          }
        }
      } catch {
        // Metadata is best-effort; never block completion on a backend error.
      }

      return { suggestions };
    },
  });
}
