// SQL keyword set used for static autocomplete suggestions. e6data speaks
// ANSI-compatible SQL; this is a pragmatic subset, not an exhaustive grammar.
export const SQL_KEYWORDS: string[] = [
  'SELECT', 'FROM', 'WHERE', 'GROUP BY', 'ORDER BY', 'HAVING', 'LIMIT', 'OFFSET',
  'JOIN', 'LEFT JOIN', 'RIGHT JOIN', 'INNER JOIN', 'FULL OUTER JOIN', 'ON', 'AS',
  'AND', 'OR', 'NOT', 'IN', 'IS NULL', 'IS NOT NULL', 'LIKE', 'BETWEEN', 'CASE',
  'WHEN', 'THEN', 'ELSE', 'END', 'DISTINCT', 'UNION', 'UNION ALL', 'WITH',
  'COUNT', 'SUM', 'AVG', 'MIN', 'MAX', 'CAST', 'COALESCE', 'DATE_TRUNC',
  'EXTRACT', 'NOW', 'CURRENT_DATE', 'CURRENT_TIMESTAMP',
];

// Grafana time macros offered as snippets in the editor.
export const E6_MACROS: string[] = [
  '$__timeFilter()',
  '$__timeFrom',
  '$__timeTo',
  '$__unixEpochFilter()',
  '$__unixEpochFrom',
  '$__unixEpochTo',
  '$__intervalMs',
];
