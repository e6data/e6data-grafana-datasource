# Example queries

Copy/paste these into the Grafana **Explore** view (or a panel) against the
e6data datasource. Format dropdown notes are inline.

## Time series — daily store-sales totals (TPC-DS)

Format: **Time series**. Yields ~31 daily points spanning Jan 2001 against the
`tpcds_1000_delta` sample dataset. The `"time"` alias is double-quoted because
`time` is a reserved word in e6data SQL.

```sql
SELECT
  d.d_date                       AS "time",
  SUM(s.ss_sales_price)::DOUBLE  AS sales
FROM "glue-1"."tpcds_1000_delta"."store_sales" s
JOIN "glue-1"."tpcds_1000_delta"."date_dim"    d
  ON s.ss_sold_date_sk = d.d_date_sk
WHERE d.d_date BETWEEN DATE '2001-01-01' AND DATE '2001-01-31'
GROUP BY d.d_date
ORDER BY "time"
```

Tweak knobs:

- **Multiple series** — group by an extra dimension (the result is wide-pivoted
  into one line per value):
  ```sql
  SELECT d.d_date AS "time", i.i_category, SUM(s.ss_sales_price)::DOUBLE AS sales
  FROM "glue-1"."tpcds_1000_delta"."store_sales" s
  JOIN "glue-1"."tpcds_1000_delta"."date_dim" d ON s.ss_sold_date_sk = d.d_date_sk
  JOIN "glue-1"."tpcds_1000_delta"."item"     i ON s.ss_item_sk      = i.i_item_sk
  WHERE d.d_date BETWEEN DATE '2001-01-01' AND DATE '2001-01-31'
  GROUP BY d.d_date, i.i_category
  ORDER BY "time"
  ```
- **Wider range** — adjust the `BETWEEN` bounds; the dataset spans 1998–2003.
- **Follow the dashboard time picker** — swap the `WHERE` for
  `WHERE $__timeFilter(d.d_date)`; pin an absolute panel range (TPC-DS dates
  are historical, so "Last 6 hours" returns nothing).
